package service

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/vuhn/harness-engineering-demo/api/domain/gateway"
	"github.com/vuhn/harness-engineering-demo/api/domain/model"
	"github.com/vuhn/harness-engineering-demo/api/internal/apperror"
	"github.com/vuhn/harness-engineering-demo/api/service/helper"
	"github.com/vuhn/harness-engineering-demo/api/usecase"
	"github.com/vuhn/harness-engineering-demo/api/usecase/input"
	"github.com/vuhn/harness-engineering-demo/api/usecase/output"
)

// AccessLoaderService implements usecase.AccessLoader.
type AccessLoaderService struct {
	work     gateway.UnitOfWork
	writer   gateway.AccessWriter
	pageSize int
	log      *slog.Logger
}

var _ usecase.AccessLoader = (*AccessLoaderService)(nil)

// NewAccessLoaderService returns a loader that reads pageSize records at a time.
func NewAccessLoaderService(work gateway.UnitOfWork, writer gateway.AccessWriter, pageSize int, log *slog.Logger) *AccessLoaderService {
	return &AccessLoaderService{work: work, writer: writer, pageSize: pageSize, log: log}
}

// LoadAccess holds the access lock alone from the first read to the last write,
// so that it cannot put back a tuple that a running change is removing.
func (s *AccessLoaderService) LoadAccess(ctx context.Context, _ input.AccessLoader) (*output.AccessLoader, error) {
	var out output.AccessLoader
	locks := model.Locks{Access: model.AccessLockExclusive}
	err := s.work.Do(ctx, locks, func(ctx context.Context, repos gateway.Repositories) error {
		for _, load := range []func(context.Context, gateway.AccessRecordRepository, *output.AccessLoader) error{
			s.loadPlatformAdmins, s.loadTenants, s.loadMemberships,
		} {
			if err := load(ctx, repos.AccessRecords, &out); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		s.log.ErrorContext(ctx, "load access", "error", err)
		return nil, fmt.Errorf("load access: %w", apperror.ErrUnavailable.WithCause(err))
	}
	return &out, nil
}

func (s *AccessLoaderService) loadPlatformAdmins(ctx context.Context, records gateway.AccessRecordRepository, out *output.AccessLoader) error {
	for after := ""; ; {
		ids, err := records.ListPlatformAdminIDs(ctx, after, s.pageSize)
		if err != nil {
			return err
		}
		var tuples []model.AccessTuple
		for _, id := range ids {
			tuples = append(tuples, helper.PlatformAdminTuple(id))
		}
		out.PlatformAdmins += len(ids)
		if err := s.send(ctx, tuples, out); err != nil {
			return err
		}
		if len(ids) < s.pageSize {
			return nil
		}
		after = ids[len(ids)-1]
	}
}

func (s *AccessLoaderService) loadTenants(ctx context.Context, records gateway.AccessRecordRepository, out *output.AccessLoader) error {
	for after := ""; ; {
		tenants, err := records.ListTenantAccess(ctx, after, s.pageSize)
		if err != nil {
			return err
		}
		var tuples []model.AccessTuple
		for _, t := range tenants {
			tuples = append(tuples, helper.TenantTuples(t)...)
		}
		out.Tenants += len(tenants)
		if err := s.send(ctx, tuples, out); err != nil {
			return err
		}
		if len(tenants) < s.pageSize {
			return nil
		}
		after = tenants[len(tenants)-1].TenantID
	}
}

func (s *AccessLoaderService) loadMemberships(ctx context.Context, records gateway.AccessRecordRepository, out *output.AccessLoader) error {
	for after := (model.MembershipKey{}); ; {
		memberships, err := records.ListMemberships(ctx, after, s.pageSize)
		if err != nil {
			return err
		}
		var tuples []model.AccessTuple
		for _, m := range memberships {
			tuple, err := helper.MembershipTuple(m)
			if err != nil {
				return err
			}
			tuples = append(tuples, *tuple)
		}
		out.Memberships += len(memberships)
		if err := s.send(ctx, tuples, out); err != nil {
			return err
		}
		if len(memberships) < s.pageSize {
			return nil
		}
		last := memberships[len(memberships)-1]
		after = model.MembershipKey{TenantID: last.TenantID, UserID: last.UserID}
	}
}

// send only adds: the load reads nothing from the access system and removes nothing.
func (s *AccessLoaderService) send(ctx context.Context, tuples []model.AccessTuple, out *output.AccessLoader) error {
	if len(tuples) == 0 {
		return nil
	}
	if err := s.writer.Apply(ctx, model.AccessChange{Writes: tuples}); err != nil {
		return err
	}
	out.Tuples += len(tuples)
	return nil
}
