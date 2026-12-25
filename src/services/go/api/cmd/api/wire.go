package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"

	"github.com/vuhn/harness-engineering-demo/api/internal/domain/gateway"
	grpchandler "github.com/vuhn/harness-engineering-demo/api/internal/handler/grpc"
	adminhandler "github.com/vuhn/harness-engineering-demo/api/internal/handler/grpc/admin"
	grpchelper "github.com/vuhn/harness-engineering-demo/api/internal/handler/grpc/helper"
	"github.com/vuhn/harness-engineering-demo/api/internal/handler/interceptor"
	"github.com/vuhn/harness-engineering-demo/api/internal/infrastructure/argon2"
	"github.com/vuhn/harness-engineering-demo/api/internal/infrastructure/jwt"
	"github.com/vuhn/harness-engineering-demo/api/internal/infrastructure/memory"
	"github.com/vuhn/harness-engineering-demo/api/internal/infrastructure/openfga"
	"github.com/vuhn/harness-engineering-demo/api/internal/infrastructure/postgres"
	activitylog "github.com/vuhn/harness-engineering-demo/api/internal/infrastructure/slog"
	"github.com/vuhn/harness-engineering-demo/api/internal/service"
	adminservice "github.com/vuhn/harness-engineering-demo/api/internal/service/admin"
	servicehelper "github.com/vuhn/harness-engineering-demo/api/internal/service/helper"
	adminv1 "github.com/vuhn/harness-engineering-demo/proto/go/admin/v1"
	apiv1 "github.com/vuhn/harness-engineering-demo/proto/go/core/v1"
)

const (
	// the shortest token secret accepted, in bytes
	minSecretBytes = 32
	tokenIssuer    = "knowledge-hub-api"
)

// config is read from the environment by main, the only place that does.
type config struct {
	addr        string
	databaseURL string
	tokenSecret string
	fga         openfga.Config
}

// loadConfig applies the environment over the defaults and names the first
// setting that is missing or unusable.
func loadConfig(getenv func(string) string) (*config, error) {
	cfg := config{addr: "127.0.0.1:50051",
		databaseURL: getenv("DATABASE_URL"), tokenSecret: getenv("AUTH_TOKEN_SECRET")}
	if v := getenv("API_ADDR"); v != "" {
		cfg.addr = v
	}
	if cfg.databaseURL == "" {
		return nil, fmt.Errorf("DATABASE_URL is not set: run make fga-setup, then make run")
	}
	if len(cfg.tokenSecret) < minSecretBytes {
		return nil, fmt.Errorf("AUTH_TOKEN_SECRET needs at least %d bytes: run make fga-setup, then make run", minSecretBytes)
	}
	for _, setting := range []struct {
		name  string
		value *string
	}{
		{"FGA_API_URL", &cfg.fga.APIURL},
		{"FGA_API_TOKEN", &cfg.fga.APIToken},
		{"FGA_STORE_ID", &cfg.fga.StoreID},
		{"FGA_MODEL_ID", &cfg.fga.ModelID},
	} {
		if *setting.value = getenv(setting.name); *setting.value == "" {
			return nil, fmt.Errorf("%s is not set: run make fga-setup, then make run", setting.name)
		}
	}
	return &cfg, nil
}

// stores is the data the server reads, which tests replace.
type stores struct {
	users   gateway.UserRepository
	tenants gateway.TenantRepository
	items   gateway.ItemRepository
	access  gateway.AccessChecker
	members gateway.MembershipRepository
	work    gateway.UnitOfWork
	writer  gateway.AccessWriter
}

// build is the composition root: with newServer, the only code that names
// concrete types. The returned function closes the database pool. Neither it nor
// the OpenFGA client connects before first use.
func build(ctx context.Context, cfg config) (*grpc.Server, func(), error) {
	fga, err := openfga.NewClient(cfg.fga)
	if err != nil {
		return nil, nil, err
	}
	pool, err := postgres.Open(ctx, cfg.databaseURL)
	if err != nil {
		return nil, nil, err
	}
	srv, err := newServer(cfg, stores{
		users:   postgres.NewUserRepository(pool),
		tenants: postgres.NewTenantRepository(pool),
		items:   postgres.NewItemRepository(pool),
		access:  openfga.NewAccessChecker(fga),
		members: postgres.NewMembershipRepository(pool),
		work:    postgres.NewUnitOfWork(pool),
		writer:  openfga.NewAccessWriter(fga),
	}, slog.New(slog.NewJSONHandler(os.Stderr, nil)))
	if err != nil {
		pool.Close()
		return nil, nil, err
	}
	return srv, pool.Close, nil
}

// newServer wires the server over the stores.
func newServer(cfg config, data stores, logger *slog.Logger) (*grpc.Server, error) {
	// every layer's records carry the request id of the call
	logger = slog.New(interceptor.NewRequestIDHandler(logger.Handler()))
	validator := grpchelper.NewStructValidator()

	passwords, err := argon2.NewPasswordVerifier(service.ConcurrentVerifications)
	if err != nil {
		return nil, err
	}
	signIn := service.NewPasswordSignInService(
		memory.NewSignInLimiter(service.SignInFailureLimit, service.SignInFailureWindow, service.SignInTrackedKeys, time.Now),
		data.users, passwords,
		jwt.NewTokenIssuer([]byte(cfg.tokenSecret), tokenIssuer, service.TokenLifetime, time.Now),
	)

	tokens := jwt.NewTokenVerifier([]byte(cfg.tokenSecret), tokenIssuer, time.Now)
	callers := servicehelper.NewTokenCallerIdentifier(tokens, data.users)
	myTenantLister := service.NewMyTenantListerService(callers, data.tenants)

	activities := activitylog.NewActivityRecorder(logger)
	accessWrites := servicehelper.NewUnitAccessWriteGuard(data.work, data.writer)

	insideTenant := servicehelper.NewTenantPermissionAuthorizer(callers, data.tenants, data.items, data.access)
	itemPager := servicehelper.NewVisibleItemPager(data.items, data.access)
	folderDescriber := servicehelper.NewCheckedFolderDescriber(data.items, data.access)
	topFolderLister := service.NewTopFolderListerService(insideTenant, itemPager)
	folderChildrenLister := service.NewFolderChildrenListerService(insideTenant, itemPager)
	folderViewer := service.NewFolderViewerService(insideTenant, folderDescriber)
	folderCreator := service.NewFolderCreatorService(insideTenant, accessWrites, activities, folderDescriber)
	folderRenamer := service.NewFolderRenamerService(insideTenant, data.items, activities, folderDescriber)
	folderMover := service.NewFolderMoverService(insideTenant, accessWrites, activities, folderDescriber)
	folderDeleter := service.NewFolderDeleterService(insideTenant, accessWrites, activities)

	permissions := servicehelper.NewPermissionAuthorizer(tokens, data.users, data.access)
	tenantLister := adminservice.NewTenantListerService(permissions, data.tenants)
	tenantViewer := adminservice.NewTenantViewerService(permissions, data.tenants)

	userLister := adminservice.NewUserListerService(permissions, data.users)
	userViewer := adminservice.NewUserViewerService(permissions, data.users)
	userCreator := adminservice.NewUserCreatorService(permissions, passwords, data.users, activities)
	userEditor := adminservice.NewUserEditorService(permissions, data.users, activities)

	tenantCreator := adminservice.NewTenantCreatorService(permissions, accessWrites, activities)
	memberLister := adminservice.NewMemberListerService(permissions, data.tenants, data.members)
	memberAdder := adminservice.NewMemberAdderService(permissions, accessWrites, activities)
	memberRoleChanger := adminservice.NewMemberRoleChangerService(permissions, accessWrites, activities)
	memberRemover := adminservice.NewMemberRemoverService(permissions, accessWrites, activities)
	tenantDeleter := adminservice.NewTenantDeleterService(permissions, accessWrites, activities)
	tenantReactivator := adminservice.NewTenantReactivatorService(permissions, accessWrites, activities)
	tenantSuspender := adminservice.NewTenantSuspenderService(permissions, accessWrites, activities)
	tenantAssistant := adminservice.NewTenantAssistantSetterService(permissions, accessWrites, activities)
	tenantRenamer := adminservice.NewTenantRenamerService(permissions, data.tenants, activities)

	adminGranter := adminservice.NewPlatformAdminGranterService(permissions, accessWrites, activities)

	adminRevoker := adminservice.NewPlatformAdminRevokerService(permissions, accessWrites, activities)

	userDeactivator := adminservice.NewUserDeactivatorService(permissions, accessWrites, activities)

	userReactivator := adminservice.NewUserReactivatorService(permissions, accessWrites, activities)

	// the order matters: the request id first, and the response log outside the
	// error interceptor, to see the status the caller gets
	srv := grpc.NewServer(grpc.ChainUnaryInterceptor(
		interceptor.RequestLogInterceptor(logger),
		interceptor.ResponseLogInterceptor(logger, time.Now),
		interceptor.ErrorInterceptor(logger),
	))
	apiv1.RegisterAuthServiceServer(srv, grpchandler.NewAuthHandler(signIn, validator))
	apiv1.RegisterTenantServiceServer(srv, grpchandler.NewTenantHandler(myTenantLister, validator))
	apiv1.RegisterFolderServiceServer(srv, grpchandler.NewFolderHandler(grpchandler.FolderUseCases{
		TopLister: topFolderLister, ChildrenLister: folderChildrenLister, Viewer: folderViewer, Creator: folderCreator, Renamer: folderRenamer,
		Mover: folderMover, Deleter: folderDeleter,
	}, validator))
	adminv1.RegisterTenantServiceServer(srv, adminhandler.NewTenantHandler(adminhandler.TenantUseCases{
		Lister: tenantLister, Viewer: tenantViewer, Creator: tenantCreator, Members: memberLister, Deleter: tenantDeleter, Reactivator: tenantReactivator, Suspender: tenantSuspender, AssistantSetter: tenantAssistant, Renamer: tenantRenamer,
	}, validator))
	adminv1.RegisterMembershipServiceServer(srv, adminhandler.NewMembershipHandler(adminhandler.MembershipUseCases{
		Adder: memberAdder, Changer: memberRoleChanger, Remover: memberRemover,
	}, validator))
	adminv1.RegisterUserServiceServer(srv, adminhandler.NewUserHandler(adminhandler.UserUseCases{
		Lister: userLister, Viewer: userViewer, Creator: userCreator, Editor: userEditor, Deactivator: userDeactivator, Reactivator: userReactivator,
	}, validator))
	adminv1.RegisterPlatformAdminServiceServer(srv, adminhandler.NewPlatformAdminHandler(adminhandler.PlatformAdminUseCases{
		Granter: adminGranter, Revoker: adminRevoker,
	}, validator))
	healthpb.RegisterHealthServer(srv, health.NewServer())
	return srv, nil
}
