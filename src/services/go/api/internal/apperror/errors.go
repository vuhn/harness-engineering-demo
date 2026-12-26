package apperror

// The errors of the service. Add one here when a caller has to tell a new case
// apart, and list its code in docs/service-contracts.md "Error codes".
var (
	// ErrInvalidInput means the caller supplied input the service rejects.
	ErrInvalidInput = New(KindInvalidInput, "invalid_input").WithMessage("invalid input")
	// ErrInvalidCredentials means a sign-in was refused. It never says why.
	ErrInvalidCredentials = New(KindUnauthenticated, "invalid_credentials").WithMessage("invalid username or password")
	// ErrUnauthenticated means the request has no valid token of an active user.
	ErrUnauthenticated = New(KindUnauthenticated, "unauthenticated").WithMessage("unauthenticated")
	// ErrPermissionDenied means the actor may not do the operation.
	ErrPermissionDenied = New(KindPermissionDenied, "permission_denied").WithMessage("permission denied")
	// ErrNotFound means the record asked for does not exist.
	ErrNotFound = New(KindNotFound, "not_found").WithMessage("not found")
	// ErrUserDeactivated means the operation names a user who may not be given access.
	ErrUserDeactivated = New(KindFailedPrecondition, "user_deactivated").WithMessage("user is deactivated")
	// ErrInvalidMove means a folder would end up inside itself.
	ErrInvalidMove = New(KindFailedPrecondition, "invalid_move").
			WithMessage("a folder cannot be moved into itself or a folder inside it")
	// ErrTreeTooDeep means the change would put an item below the deepest level.
	ErrTreeTooDeep = New(KindFailedPrecondition, "tree_too_deep").WithMessage("folders can be nested at most 32 levels deep")
	// ErrAlreadyExists means a record of that name or key is already there.
	ErrAlreadyExists = New(KindAlreadyExists, "already_exists").WithMessage("already exists")
	// ErrLastTenantAdmin means the change would leave a tenant without an active
	// tenant_admin.
	ErrLastTenantAdmin = New(KindConflict, "last_tenant_admin").
				WithMessage("a tenant needs at least one active tenant admin")
	// ErrLastPlatformAdmin means the change would leave no active platform admin.
	ErrLastPlatformAdmin = New(KindConflict, "last_platform_admin").
				WithMessage("at least one active platform admin is needed")
	// ErrTooManyAttempts means the caller must wait before trying again.
	ErrTooManyAttempts = New(KindTooManyAttempts, "too_many_attempts").WithMessage("too many attempts")
	// ErrUnavailable means a system the operation needs failed or could not be reached.
	ErrUnavailable = New(KindUnavailable, "unavailable").WithMessage("unavailable")
	// ErrInternal is any other failure.
	ErrInternal = New(KindInternal, "internal_error").WithMessage("internal error")
)
