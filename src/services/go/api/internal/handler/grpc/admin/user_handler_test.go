package admin_test

import (
	"errors"
	"testing"
	"time"

	"go.uber.org/mock/gomock"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/vuhn/harness-engineering-demo/api/internal/apperror"
	"github.com/vuhn/harness-engineering-demo/api/internal/handler/grpc/admin"
	helpermocks "github.com/vuhn/harness-engineering-demo/api/internal/handler/grpc/helper/mocks"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/admin/input"
	usecasemocks "github.com/vuhn/harness-engineering-demo/api/internal/usecase/admin/mocks"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/admin/output"
	adminv1 "github.com/vuhn/harness-engineering-demo/proto/go/admin/v1"
)

// userMocks is what a UserHandler is built from.
type userMocks struct {
	validator   *helpermocks.MockValidator
	lister      *usecasemocks.MockUserLister
	viewer      *usecasemocks.MockUserViewer
	creator     *usecasemocks.MockUserCreator
	editor      *usecasemocks.MockUserEditor
	deactivator *usecasemocks.MockUserDeactivator
	reactivator *usecasemocks.MockUserReactivator
}

func newUserHandler(t *testing.T) (userMocks, *admin.UserHandler) {
	ctrl := gomock.NewController(t)
	m := userMocks{
		validator:   helpermocks.NewMockValidator(ctrl),
		lister:      usecasemocks.NewMockUserLister(ctrl),
		viewer:      usecasemocks.NewMockUserViewer(ctrl),
		creator:     usecasemocks.NewMockUserCreator(ctrl),
		editor:      usecasemocks.NewMockUserEditor(ctrl),
		deactivator: usecasemocks.NewMockUserDeactivator(ctrl),
		reactivator: usecasemocks.NewMockUserReactivator(ctrl),
	}
	return m, admin.NewUserHandler(admin.UserUseCases{Lister: m.lister, Viewer: m.viewer, Creator: m.creator,
		Editor: m.editor, Deactivator: m.deactivator, Reactivator: m.reactivator}, m.validator)
}

func TestListUsersHandler(t *testing.T) {
	type listCase struct {
		setup   func(m userMocks)
		want    *adminv1.ListUsersResponse
		wantErr error
	}
	in := input.UserLister{Token: "tok", PageSize: 3}
	tests := map[string]listCase{
		"ok": {want: &adminv1.ListUsersResponse{NextPageToken: "n"}, setup: func(m userMocks) {
			gomock.InOrder(
				m.validator.EXPECT().Validate(gomock.Any(), in).Return(nil),
				m.lister.EXPECT().ListUsers(gomock.Any(), in).Return(&output.UserLister{NextPageToken: "n"}, nil),
			)
		}},
		"invalid input does not reach the usecase": {wantErr: apperror.ErrInvalidInput, setup: func(m userMocks) {
			m.validator.EXPECT().Validate(gomock.Any(), in).Return(apperror.ErrInvalidInput)
		}},
		"the usecase's error is returned as it is": {wantErr: apperror.ErrPermissionDenied, setup: func(m userMocks) {
			m.validator.EXPECT().Validate(gomock.Any(), in).Return(nil)
			m.lister.EXPECT().ListUsers(gomock.Any(), in).Return(nil, apperror.ErrPermissionDenied)
		}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			m, handler := newUserHandler(t)
			tc.setup(m)

			res, err := handler.ListUsers(bearer(), &adminv1.ListUsersRequest{PageSize: 3})

			if !errors.Is(err, tc.wantErr) || !proto.Equal(res, tc.want) {
				t.Errorf("ListUsers = %v, %v, want %v, %v", res, err, tc.want, tc.wantErr)
			}
		})
	}
}

func TestGetUserHandler(t *testing.T) {
	type viewCase struct {
		setup   func(m userMocks)
		want    *adminv1.GetUserResponse
		wantErr error
	}
	in := input.UserViewer{Token: "tok", UserID: "u1"}
	tests := map[string]viewCase{
		"ok": {want: &adminv1.GetUserResponse{User: &adminv1.User{Id: "u1", CreatedAt: timestamppb.New(time.Time{})}},
			setup: func(m userMocks) {
				gomock.InOrder(
					m.validator.EXPECT().Validate(gomock.Any(), in).Return(nil),
					m.viewer.EXPECT().GetUser(gomock.Any(), in).Return(&output.UserViewer{User: output.User{ID: "u1"}}, nil),
				)
			}},
		"invalid input does not reach the usecase": {wantErr: apperror.ErrInvalidInput, setup: func(m userMocks) {
			m.validator.EXPECT().Validate(gomock.Any(), in).Return(apperror.ErrInvalidInput)
		}},
		"the usecase's error is returned as it is": {wantErr: apperror.ErrNotFound, setup: func(m userMocks) {
			m.validator.EXPECT().Validate(gomock.Any(), in).Return(nil)
			m.viewer.EXPECT().GetUser(gomock.Any(), in).Return(nil, apperror.ErrNotFound)
		}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			m, handler := newUserHandler(t)
			tc.setup(m)

			res, err := handler.GetUser(bearer(), &adminv1.GetUserRequest{UserId: "u1"})

			if !errors.Is(err, tc.wantErr) || !proto.Equal(res, tc.want) {
				t.Errorf("GetUser = %v, %v, want %v, %v", res, err, tc.want, tc.wantErr)
			}
		})
	}
}

func TestCreateUserHandler(t *testing.T) {
	type createCase struct {
		setup   func(m userMocks)
		want    *adminv1.CreateUserResponse
		wantErr error
	}
	in := input.UserCreator{Token: "tok", Username: "ann"}
	tests := map[string]createCase{
		"ok": {want: &adminv1.CreateUserResponse{User: &adminv1.User{Id: "u1", CreatedAt: timestamppb.New(time.Time{})}},
			setup: func(m userMocks) {
				gomock.InOrder(
					m.validator.EXPECT().Validate(gomock.Any(), in).Return(nil),
					m.creator.EXPECT().CreateUser(gomock.Any(), in).Return(&output.UserCreator{User: output.User{ID: "u1"}}, nil),
				)
			}},
		"invalid input does not reach the usecase": {wantErr: apperror.ErrInvalidInput, setup: func(m userMocks) {
			m.validator.EXPECT().Validate(gomock.Any(), in).Return(apperror.ErrInvalidInput)
		}},
		"the usecase's error is returned as it is": {wantErr: apperror.ErrAlreadyExists, setup: func(m userMocks) {
			m.validator.EXPECT().Validate(gomock.Any(), in).Return(nil)
			m.creator.EXPECT().CreateUser(gomock.Any(), in).Return(nil, apperror.ErrAlreadyExists)
		}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			m, handler := newUserHandler(t)
			tc.setup(m)

			res, err := handler.CreateUser(bearer(), &adminv1.CreateUserRequest{Username: "ann"})

			if !errors.Is(err, tc.wantErr) || !proto.Equal(res, tc.want) {
				t.Errorf("CreateUser = %v, %v, want %v, %v", res, err, tc.want, tc.wantErr)
			}
		})
	}
}

func TestEditUserHandler(t *testing.T) {
	type editCase struct {
		setup   func(m userMocks)
		want    *adminv1.EditUserResponse
		wantErr error
	}
	in := input.UserEditor{Token: "tok", UserID: "u1", DisplayName: "New"}
	tests := map[string]editCase{
		"ok": {want: &adminv1.EditUserResponse{User: &adminv1.User{Id: "u1", CreatedAt: timestamppb.New(time.Time{})}},
			setup: func(m userMocks) {
				gomock.InOrder(
					m.validator.EXPECT().Validate(gomock.Any(), in).Return(nil),
					m.editor.EXPECT().EditUser(gomock.Any(), in).Return(&output.UserEditor{User: output.User{ID: "u1"}}, nil),
				)
			}},
		"invalid input does not reach the usecase": {wantErr: apperror.ErrInvalidInput, setup: func(m userMocks) {
			m.validator.EXPECT().Validate(gomock.Any(), in).Return(apperror.ErrInvalidInput)
		}},
		"the usecase's error is returned as it is": {wantErr: apperror.ErrNotFound, setup: func(m userMocks) {
			m.validator.EXPECT().Validate(gomock.Any(), in).Return(nil)
			m.editor.EXPECT().EditUser(gomock.Any(), in).Return(nil, apperror.ErrNotFound)
		}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			m, handler := newUserHandler(t)
			tc.setup(m)

			res, err := handler.EditUser(bearer(), &adminv1.EditUserRequest{UserId: "u1", DisplayName: "New"})

			if !errors.Is(err, tc.wantErr) || !proto.Equal(res, tc.want) {
				t.Errorf("EditUser = %v, %v, want %v, %v", res, err, tc.want, tc.wantErr)
			}
		})
	}
}

func TestDeactivateUserHandler(t *testing.T) {
	type deactivateCase struct {
		setup   func(m userMocks)
		wantID  string
		wantErr error
	}
	in := input.UserDeactivator{Token: "tok", UserID: "u1"}
	tests := map[string]deactivateCase{
		"ok": {wantID: "u1", setup: func(m userMocks) {
			gomock.InOrder(
				m.validator.EXPECT().Validate(gomock.Any(), in).Return(nil),
				m.deactivator.EXPECT().DeactivateUser(gomock.Any(), in).
					Return(&output.UserDeactivator{User: output.User{ID: "u1"}}, nil),
			)
		}},
		"invalid input does not reach the usecase": {wantErr: apperror.ErrInvalidInput, setup: func(m userMocks) {
			m.validator.EXPECT().Validate(gomock.Any(), in).Return(apperror.ErrInvalidInput)
		}},
		"the usecase's error is returned as it is": {wantErr: apperror.ErrLastPlatformAdmin, setup: func(m userMocks) {
			m.validator.EXPECT().Validate(gomock.Any(), in).Return(nil)
			m.deactivator.EXPECT().DeactivateUser(gomock.Any(), in).Return(nil, apperror.ErrLastPlatformAdmin)
		}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			m, handler := newUserHandler(t)
			tc.setup(m)

			res, err := handler.DeactivateUser(bearer(), &adminv1.DeactivateUserRequest{UserId: "u1"})

			if !errors.Is(err, tc.wantErr) || res.GetUser().GetId() != tc.wantID {
				t.Errorf("DeactivateUser = %v, %v, want %q, %v", res, err, tc.wantID, tc.wantErr)
			}
		})
	}
}

func TestReactivateUserHandler(t *testing.T) {
	type reactivateCase struct {
		setup   func(m userMocks)
		wantID  string
		wantErr error
	}
	in := input.UserReactivator{Token: "tok", UserID: "u1"}
	tests := map[string]reactivateCase{
		"ok": {wantID: "u1", setup: func(m userMocks) {
			gomock.InOrder(
				m.validator.EXPECT().Validate(gomock.Any(), in).Return(nil),
				m.reactivator.EXPECT().ReactivateUser(gomock.Any(), in).
					Return(&output.UserReactivator{User: output.User{ID: "u1"}}, nil),
			)
		}},
		"invalid input does not reach the usecase": {wantErr: apperror.ErrInvalidInput, setup: func(m userMocks) {
			m.validator.EXPECT().Validate(gomock.Any(), in).Return(apperror.ErrInvalidInput)
		}},
		"the usecase's error is returned as it is": {wantErr: apperror.ErrNotFound, setup: func(m userMocks) {
			m.validator.EXPECT().Validate(gomock.Any(), in).Return(nil)
			m.reactivator.EXPECT().ReactivateUser(gomock.Any(), in).Return(nil, apperror.ErrNotFound)
		}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			m, handler := newUserHandler(t)
			tc.setup(m)

			res, err := handler.ReactivateUser(bearer(), &adminv1.ReactivateUserRequest{UserId: "u1"})

			if !errors.Is(err, tc.wantErr) || res.GetUser().GetId() != tc.wantID {
				t.Errorf("ReactivateUser = %v, %v, want %q, %v", res, err, tc.wantID, tc.wantErr)
			}
		})
	}
}
