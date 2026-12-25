package service_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/go-cmp/cmp"
	"go.uber.org/mock/gomock"

	"github.com/vuhn/harness-engineering-demo/api/internal/apperror"
	"github.com/vuhn/harness-engineering-demo/api/internal/domain/gateway"
	gatewaymocks "github.com/vuhn/harness-engineering-demo/api/internal/domain/gateway/mocks"
	"github.com/vuhn/harness-engineering-demo/api/internal/domain/model"
	"github.com/vuhn/harness-engineering-demo/api/internal/service"
	helpermocks "github.com/vuhn/harness-engineering-demo/api/internal/usecase/helper/mocks"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/input"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/output"
)

// folderMocks are what a service that changes folders is built from.
type folderMocks struct {
	// t is told when a change answers an error that is no application error
	t          gomock.TestReporter
	authorizer *helpermocks.MockTenantAuthorizer
	guard      *helpermocks.MockAccessWriteGuard
	items      *gatewaymocks.MockItemStore
	activities *gatewaymocks.MockActivityRecorder
	describer  *helpermocks.MockFolderDescriber
	// sent is what the service asked the guard to send
	sent *model.AccessChange
}

func newFolderMocks(ctrl *gomock.Controller) *folderMocks {
	return &folderMocks{
		t:          ctrl.T,
		authorizer: helpermocks.NewMockTenantAuthorizer(ctrl),
		guard:      helpermocks.NewMockAccessWriteGuard(ctrl),
		items:      gatewaymocks.NewMockItemStore(ctrl),
		activities: gatewaymocks.NewMockActivityRecorder(ctrl),
		describer:  helpermocks.NewMockFolderDescriber(ctrl),
	}
}

// write plays the guard over the mocked items: it runs the change under the lock
// of the tenant, keeps the tuples and answers failure when the change did not.
func (m *folderMocks) write(failure error) *helpermocks.MockAccessWriteGuardWriteCall {
	return m.guard.EXPECT().Write(gomock.Any(), model.Locks{Access: model.AccessLockShared, TenantID: "t1"}, gomock.Any()).DoAndReturn(
		func(ctx context.Context, _ model.Locks,
			change func(context.Context, gateway.Repositories) (*model.AccessChange, error)) error {
			sent, err := change(ctx, gateway.Repositories{Items: m.items})
			var known *apperror.AppError
			if err != nil && !errors.As(err, &known) {
				m.t.Errorf("the change answered %v, not an application error", err)
			}
			if err != nil {
				return err
			}
			m.sent = sent
			return failure
		})
}

// allowOn is an allowed check on a folder of t1.
func (m *folderMocks) allowOn(folderID, permission string) *helpermocks.MockTenantAuthorizerAuthorizeItemCall {
	return m.authorizer.EXPECT().AuthorizeItem(gomock.Any(), "tok", keyOf(folderID), model.Permission(permission)).
		Return(&model.AuthorizedItem{CallerID: "u1", Item: folderNamed(folderID, "Old")}, nil)
}

func keyOf(folderID string) model.ItemKey {
	return model.ItemKey{TenantID: "t1", ID: folderID, Kind: model.ItemFolder}
}

func folderNamed(id, name string) model.Item {
	return model.Item{ID: id, TenantID: "t1", Kind: model.ItemFolder, Name: name}
}

// found is a folder read under the lock.
func found(id string) *model.Item { i := folderNamed(id, "Old"); return &i }

func activity(action model.Action, folderID string) model.Activity {
	return model.Activity{ActorID: "u1", Action: action, TargetID: folderID, TenantID: "t1"}
}

func folderObject(id string) model.Object { return model.Object{Type: model.ObjectFolder, ID: id} }

func TestFolderCreator(t *testing.T) {
	type createCase struct {
		parentID string
		setup    func(m *folderMocks)
		wantSent *model.AccessChange
		want     *output.FolderCreator
		wantErr  error
	}
	boom := errors.New("boom")
	created := folderNamed("f9", "New")
	described := &output.Folder{ID: "f9", Name: "New"}
	tenantTuple := model.AccessTuple{Subject: model.Object{Type: model.ObjectTenant, ID: "t1"}, Relation: model.RelationTenant, Object: folderObject("f9")}
	ownerTuple := model.AccessTuple{UserID: "u1", Relation: model.RelationOwner, Object: folderObject("f9")}
	params := func(parentID string) model.CreateFolderParams {
		return model.CreateFolderParams{TenantID: "t1", ParentID: parentID, Name: "New", OwnerID: "u1"}
	}
	tests := map[string]createCase{
		"at the top level": {want: &output.FolderCreator{Folder: *described},
			wantSent: &model.AccessChange{Writes: []model.AccessTuple{tenantTuple, ownerTuple}}, setup: func(m *folderMocks) {
				gomock.InOrder(
					m.authorizer.EXPECT().AuthorizeTenant(gomock.Any(), "tok", "t1", model.Permission("tenant.folder.create")).Return("u1", nil),
					m.write(nil),
					m.items.EXPECT().CreateFolder(gomock.Any(), params("")).Return(&created, nil),
					m.activities.EXPECT().Record(gomock.Any(), activity("folder.create", "f9")),
					m.describer.EXPECT().DescribeFolder(gomock.Any(), "u1", created).Return(described, nil),
				)
			}},
		"in a folder at level 31, which is the last with room": {parentID: "f1", want: &output.FolderCreator{Folder: *described},
			wantSent: &model.AccessChange{Writes: []model.AccessTuple{tenantTuple,
				{Subject: folderObject("f1"), Relation: model.RelationParent, Object: folderObject("f9")}, ownerTuple}}, setup: func(m *folderMocks) {
				gomock.InOrder(
					m.allowOn("f1", "tenant.folder.create"),
					m.write(nil),
					m.items.EXPECT().FindItem(gomock.Any(), keyOf("f1")).Return(found("f1"), nil),
					m.items.EXPECT().FindPlace(gomock.Any(), "t1", "f1").Return(&model.ItemPlace{Level: 31}, nil),
					m.items.EXPECT().CreateFolder(gomock.Any(), params("f1")).Return(&created, nil),
					m.activities.EXPECT().Record(gomock.Any(), activity("folder.create", "f9")),
					m.describer.EXPECT().DescribeFolder(gomock.Any(), "u1", created).Return(described, nil),
				)
			}},
		"in a folder at level 32": {parentID: "f1", wantErr: apperror.ErrTreeTooDeep, setup: func(m *folderMocks) {
			m.allowOn("f1", "tenant.folder.create")
			m.write(nil)
			m.items.EXPECT().FindItem(gomock.Any(), keyOf("f1")).Return(found("f1"), nil)
			m.items.EXPECT().FindPlace(gomock.Any(), "t1", "f1").Return(&model.ItemPlace{Level: 32}, nil)
		}},
		"the parent was deleted meanwhile": {parentID: "f1", wantErr: apperror.ErrNotFound, setup: func(m *folderMocks) {
			m.allowOn("f1", "tenant.folder.create")
			m.write(nil)
			m.items.EXPECT().FindItem(gomock.Any(), keyOf("f1")).Return(nil, nil)
		}},
		"refused in the tenant": {wantErr: apperror.ErrNotFound, setup: func(m *folderMocks) {
			m.authorizer.EXPECT().AuthorizeTenant(gomock.Any(), "tok", "t1", gomock.Any()).Return("", apperror.ErrNotFound)
		}},
		"refused on the parent": {parentID: "f1", wantErr: apperror.ErrPermissionDenied, setup: func(m *folderMocks) {
			m.authorizer.EXPECT().AuthorizeItem(gomock.Any(), "tok", keyOf("f1"), gomock.Any()).Return(nil, apperror.ErrPermissionDenied)
		}},
		"the parent cannot be read": {parentID: "f1", wantErr: apperror.ErrUnavailable, setup: func(m *folderMocks) {
			m.allowOn("f1", "tenant.folder.create")
			m.write(nil)
			m.items.EXPECT().FindItem(gomock.Any(), keyOf("f1")).Return(nil, boom)
		}},
		"the level cannot be read": {parentID: "f1", wantErr: apperror.ErrUnavailable, setup: func(m *folderMocks) {
			m.allowOn("f1", "tenant.folder.create")
			m.write(nil)
			m.items.EXPECT().FindItem(gomock.Any(), keyOf("f1")).Return(found("f1"), nil)
			m.items.EXPECT().FindPlace(gomock.Any(), "t1", "f1").Return(nil, boom)
		}},
		"the folder cannot be stored": {wantErr: apperror.ErrUnavailable, setup: func(m *folderMocks) {
			m.authorizer.EXPECT().AuthorizeTenant(gomock.Any(), "tok", "t1", gomock.Any()).Return("u1", nil)
			m.write(nil)
			m.items.EXPECT().CreateFolder(gomock.Any(), params("")).Return(nil, boom)
		}},
		"not kept: no event": {wantErr: apperror.ErrUnavailable,
			wantSent: &model.AccessChange{Writes: []model.AccessTuple{tenantTuple, ownerTuple}}, setup: func(m *folderMocks) {
				m.authorizer.EXPECT().AuthorizeTenant(gomock.Any(), "tok", "t1", gomock.Any()).Return("u1", nil)
				m.write(apperror.ErrUnavailable)
				m.items.EXPECT().CreateFolder(gomock.Any(), params("")).Return(&created, nil)
			}},
		"kept, but it cannot be described": {wantErr: apperror.ErrUnavailable,
			wantSent: &model.AccessChange{Writes: []model.AccessTuple{tenantTuple, ownerTuple}}, setup: func(m *folderMocks) {
				m.authorizer.EXPECT().AuthorizeTenant(gomock.Any(), "tok", "t1", gomock.Any()).Return("u1", nil)
				m.write(nil)
				m.items.EXPECT().CreateFolder(gomock.Any(), params("")).Return(&created, nil)
				m.activities.EXPECT().Record(gomock.Any(), activity("folder.create", "f9"))
				m.describer.EXPECT().DescribeFolder(gomock.Any(), "u1", created).Return(nil, apperror.ErrUnavailable)
			}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			m := newFolderMocks(gomock.NewController(t))
			tc.setup(m)

			got, err := service.NewFolderCreatorService(m.authorizer, m.guard, m.activities, m.describer).CreateFolder(context.Background(),
				input.FolderCreator{Token: "tok", TenantID: "t1", ParentID: tc.parentID, Name: "New"})

			if diff := cmp.Diff(tc.want, got); diff != "" || !errors.Is(err, tc.wantErr) {
				t.Errorf("CreateFolder (-want +got):\n%s\nerror = %v, want %v", diff, err, tc.wantErr)
			}
			if diff := cmp.Diff(tc.wantSent, m.sent); diff != "" {
				t.Errorf("tuples (-want +got):\n%s", diff)
			}
		})
	}
}

func TestFolderRenamer(t *testing.T) {
	type renameCase struct {
		setup   func(m *folderMocks)
		want    *output.FolderRenamer
		wantErr error
	}
	renamed := folderNamed("f1", "New")
	described := &output.Folder{ID: "f1", Name: "New"}
	tests := map[string]renameCase{
		"renamed": {want: &output.FolderRenamer{Folder: *described}, setup: func(m *folderMocks) {
			gomock.InOrder(
				m.allowOn("f1", "tenant.folder.edit"),
				m.items.EXPECT().RenameItem(gomock.Any(), keyOf("f1"), "New").Return(&renamed, nil),
				m.activities.EXPECT().Record(gomock.Any(), activity("folder.edit", "f1")),
				m.describer.EXPECT().DescribeFolder(gomock.Any(), "u1", renamed).Return(described, nil),
			)
		}},
		"refused": {wantErr: apperror.ErrPermissionDenied, setup: func(m *folderMocks) {
			m.authorizer.EXPECT().AuthorizeItem(gomock.Any(), "tok", keyOf("f1"), gomock.Any()).Return(nil, apperror.ErrPermissionDenied)
		}},
		"deleted meanwhile: no event": {wantErr: apperror.ErrNotFound, setup: func(m *folderMocks) {
			m.allowOn("f1", "tenant.folder.edit")
			m.items.EXPECT().RenameItem(gomock.Any(), keyOf("f1"), "New").Return(nil, nil)
		}},
		"the store is down": {wantErr: apperror.ErrUnavailable, setup: func(m *folderMocks) {
			m.allowOn("f1", "tenant.folder.edit")
			m.items.EXPECT().RenameItem(gomock.Any(), keyOf("f1"), "New").Return(nil, errors.New("boom"))
		}},
		"kept, but it cannot be described": {wantErr: apperror.ErrUnavailable, setup: func(m *folderMocks) {
			m.allowOn("f1", "tenant.folder.edit")
			m.items.EXPECT().RenameItem(gomock.Any(), keyOf("f1"), "New").Return(&renamed, nil)
			m.activities.EXPECT().Record(gomock.Any(), activity("folder.edit", "f1"))
			m.describer.EXPECT().DescribeFolder(gomock.Any(), "u1", renamed).Return(nil, apperror.ErrUnavailable)
		}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			m := newFolderMocks(gomock.NewController(t))
			tc.setup(m)

			got, err := service.NewFolderRenamerService(m.authorizer, m.items, m.activities, m.describer).RenameFolder(context.Background(),
				input.FolderRenamer{Token: "tok", TenantID: "t1", FolderID: "f1", Name: "New"})

			if diff := cmp.Diff(tc.want, got); diff != "" || !errors.Is(err, tc.wantErr) {
				t.Errorf("RenameFolder (-want +got):\n%s\nerror = %v, want %v", diff, err, tc.wantErr)
			}
		})
	}
}

func TestFolderMover(t *testing.T) {
	type moveCase struct {
		destinationID string
		setup         func(m *folderMocks)
		wantSent      *model.AccessChange
		want          *output.FolderMover
		wantErr       error
	}
	boom := errors.New("boom")
	moved := folderNamed("f1", "Moved")
	described := &output.Folder{ID: "f1"}
	parent := func(id string) model.AccessTuple {
		return model.AccessTuple{Subject: folderObject(id), Relation: model.RelationParent, Object: folderObject("f1")}
	}
	params := func(destinationID string) model.MoveItemParams {
		return model.MoveItemParams{TenantID: "t1", ItemID: "f1", DestinationID: destinationID}
	}
	// up to the lock: both ends allowed, both folders read again
	intoF2 := func(m *folderMocks, place model.ItemPlace) {
		m.allowOn("f1", "tenant.folder.move")
		m.allowOn("f2", "tenant.folder.create")
		m.write(nil)
		m.items.EXPECT().FindItem(gomock.Any(), keyOf("f1")).Return(found("f1"), nil)
		m.items.EXPECT().FindItem(gomock.Any(), keyOf("f2")).Return(found("f2"), nil)
		m.items.EXPECT().FindPlace(gomock.Any(), "t1", "f1").Return(&place, nil)
	}
	tests := map[string]moveCase{
		"from one folder into another, just fitting": {destinationID: "f2", want: &output.FolderMover{Folder: *described},
			wantSent: &model.AccessChange{Writes: []model.AccessTuple{parent("f2")}, Deletes: []model.AccessTuple{parent("f0")}}, setup: func(m *folderMocks) {
				gomock.InOrder(
					m.allowOn("f1", "tenant.folder.move"),
					m.allowOn("f2", "tenant.folder.create"),
					m.write(nil),
					m.items.EXPECT().FindItem(gomock.Any(), keyOf("f1")).Return(found("f1"), nil),
					m.items.EXPECT().FindItem(gomock.Any(), keyOf("f2")).Return(found("f2"), nil),
					m.items.EXPECT().FindPlace(gomock.Any(), "t1", "f1").Return(&model.ItemPlace{ParentID: "f0", Level: 2, Height: 3}, nil),
					m.items.EXPECT().IsInside(gomock.Any(), "t1", "f2", "f1").Return(false, nil),
					m.items.EXPECT().FindPlace(gomock.Any(), "t1", "f2").Return(&model.ItemPlace{Level: 28}, nil),
					m.items.EXPECT().MoveItem(gomock.Any(), params("f2")).Return(&moved, nil),
					m.activities.EXPECT().Record(gomock.Any(), activity("folder.move", "f1")),
					m.describer.EXPECT().DescribeFolder(gomock.Any(), "u1", moved).Return(described, nil),
				)
			}},
		"to the top level": {want: &output.FolderMover{Folder: *described},
			wantSent: &model.AccessChange{Deletes: []model.AccessTuple{parent("f0")}}, setup: func(m *folderMocks) {
				gomock.InOrder(
					m.allowOn("f1", "tenant.folder.move"),
					m.authorizer.EXPECT().AuthorizeTenant(gomock.Any(), "tok", "t1", model.Permission("tenant.folder.create")).Return("u1", nil),
					m.write(nil),
					m.items.EXPECT().FindItem(gomock.Any(), keyOf("f1")).Return(found("f1"), nil),
					m.items.EXPECT().FindPlace(gomock.Any(), "t1", "f1").Return(&model.ItemPlace{ParentID: "f0", Level: 2}, nil),
					m.items.EXPECT().MoveItem(gomock.Any(), params("")).Return(&moved, nil),
					m.activities.EXPECT().Record(gomock.Any(), activity("folder.move", "f1")),
					m.describer.EXPECT().DescribeFolder(gomock.Any(), "u1", moved).Return(described, nil),
				)
			}},
		"from the top level": {destinationID: "f2", want: &output.FolderMover{Folder: *described},
			wantSent: &model.AccessChange{Writes: []model.AccessTuple{parent("f2")}}, setup: func(m *folderMocks) {
				intoF2(m, model.ItemPlace{Level: 1})
				m.items.EXPECT().IsInside(gomock.Any(), "t1", "f2", "f1").Return(false, nil)
				m.items.EXPECT().FindPlace(gomock.Any(), "t1", "f2").Return(&model.ItemPlace{Level: 1}, nil)
				m.items.EXPECT().MoveItem(gomock.Any(), params("f2")).Return(&moved, nil)
				m.activities.EXPECT().Record(gomock.Any(), activity("folder.move", "f1"))
				m.describer.EXPECT().DescribeFolder(gomock.Any(), "u1", moved).Return(described, nil)
			}},
		"to where it is: nothing changes, no event": {destinationID: "f2", want: &output.FolderMover{Folder: *described}, setup: func(m *folderMocks) {
			intoF2(m, model.ItemPlace{ParentID: "f2", Level: 2})
			m.items.EXPECT().IsInside(gomock.Any(), "t1", "f2", "f1").Return(false, nil)
			m.items.EXPECT().FindPlace(gomock.Any(), "t1", "f2").Return(&model.ItemPlace{Level: 1}, nil)
			m.describer.EXPECT().DescribeFolder(gomock.Any(), "u1", folderNamed("f1", "Old")).Return(described, nil)
		}},
		"into itself or its own subtree": {destinationID: "f2", wantErr: apperror.ErrInvalidMove, setup: func(m *folderMocks) {
			intoF2(m, model.ItemPlace{Level: 1})
			m.items.EXPECT().IsInside(gomock.Any(), "t1", "f2", "f1").Return(true, nil)
		}},
		"one level too deep, by what it carries": {destinationID: "f2", wantErr: apperror.ErrTreeTooDeep, setup: func(m *folderMocks) {
			intoF2(m, model.ItemPlace{Level: 1, Height: 3})
			m.items.EXPECT().IsInside(gomock.Any(), "t1", "f2", "f1").Return(false, nil)
			m.items.EXPECT().FindPlace(gomock.Any(), "t1", "f2").Return(&model.ItemPlace{Level: 29}, nil)
		}},
		"refused on the folder": {destinationID: "f2", wantErr: apperror.ErrPermissionDenied, setup: func(m *folderMocks) {
			m.authorizer.EXPECT().AuthorizeItem(gomock.Any(), "tok", keyOf("f1"), model.Permission("tenant.folder.move")).Return(nil, apperror.ErrPermissionDenied)
		}},
		"refused on the destination": {destinationID: "f2", wantErr: apperror.ErrNotFound, setup: func(m *folderMocks) {
			m.allowOn("f1", "tenant.folder.move")
			m.authorizer.EXPECT().AuthorizeItem(gomock.Any(), "tok", keyOf("f2"), model.Permission("tenant.folder.create")).Return(nil, apperror.ErrNotFound)
		}},
		"refused at the top level": {wantErr: apperror.ErrPermissionDenied, setup: func(m *folderMocks) {
			m.allowOn("f1", "tenant.folder.move")
			m.authorizer.EXPECT().AuthorizeTenant(gomock.Any(), "tok", "t1", model.Permission("tenant.folder.create")).Return("", apperror.ErrPermissionDenied)
		}},
		"the folder was deleted meanwhile": {destinationID: "f2", wantErr: apperror.ErrNotFound, setup: func(m *folderMocks) {
			m.allowOn("f1", "tenant.folder.move")
			m.allowOn("f2", "tenant.folder.create")
			m.write(nil)
			m.items.EXPECT().FindItem(gomock.Any(), keyOf("f1")).Return(nil, nil)
		}},
		"the destination was deleted meanwhile": {destinationID: "f2", wantErr: apperror.ErrNotFound, setup: func(m *folderMocks) {
			m.allowOn("f1", "tenant.folder.move")
			m.allowOn("f2", "tenant.folder.create")
			m.write(nil)
			m.items.EXPECT().FindItem(gomock.Any(), keyOf("f1")).Return(found("f1"), nil)
			m.items.EXPECT().FindItem(gomock.Any(), keyOf("f2")).Return(nil, nil)
		}},
		"its place cannot be read": {destinationID: "f2", wantErr: apperror.ErrUnavailable, setup: func(m *folderMocks) {
			m.allowOn("f1", "tenant.folder.move")
			m.allowOn("f2", "tenant.folder.create")
			m.write(nil)
			m.items.EXPECT().FindItem(gomock.Any(), keyOf("f1")).Return(found("f1"), nil)
			m.items.EXPECT().FindItem(gomock.Any(), keyOf("f2")).Return(found("f2"), nil)
			m.items.EXPECT().FindPlace(gomock.Any(), "t1", "f1").Return(nil, boom)
		}},
		"whether it is inside cannot be read": {destinationID: "f2", wantErr: apperror.ErrUnavailable, setup: func(m *folderMocks) {
			intoF2(m, model.ItemPlace{Level: 1})
			m.items.EXPECT().IsInside(gomock.Any(), "t1", "f2", "f1").Return(false, boom)
		}},
		"the move cannot be stored": {wantErr: apperror.ErrUnavailable, setup: func(m *folderMocks) {
			m.allowOn("f1", "tenant.folder.move")
			m.authorizer.EXPECT().AuthorizeTenant(gomock.Any(), "tok", "t1", gomock.Any()).Return("u1", nil)
			m.write(nil)
			m.items.EXPECT().FindItem(gomock.Any(), keyOf("f1")).Return(found("f1"), nil)
			m.items.EXPECT().FindPlace(gomock.Any(), "t1", "f1").Return(&model.ItemPlace{ParentID: "f0", Level: 2}, nil)
			m.items.EXPECT().MoveItem(gomock.Any(), params("")).Return(nil, boom)
		}},
		"not kept: no event": {wantErr: apperror.ErrUnavailable,
			wantSent: &model.AccessChange{Deletes: []model.AccessTuple{parent("f0")}}, setup: func(m *folderMocks) {
				m.allowOn("f1", "tenant.folder.move")
				m.authorizer.EXPECT().AuthorizeTenant(gomock.Any(), "tok", "t1", gomock.Any()).Return("u1", nil)
				m.write(apperror.ErrUnavailable)
				m.items.EXPECT().FindItem(gomock.Any(), keyOf("f1")).Return(found("f1"), nil)
				m.items.EXPECT().FindPlace(gomock.Any(), "t1", "f1").Return(&model.ItemPlace{ParentID: "f0", Level: 2}, nil)
				m.items.EXPECT().MoveItem(gomock.Any(), params("")).Return(&moved, nil)
			}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			m := newFolderMocks(gomock.NewController(t))
			tc.setup(m)

			got, err := service.NewFolderMoverService(m.authorizer, m.guard, m.activities, m.describer).MoveFolder(context.Background(),
				input.FolderMover{Token: "tok", TenantID: "t1", FolderID: "f1", DestinationID: tc.destinationID})

			if diff := cmp.Diff(tc.want, got); diff != "" || !errors.Is(err, tc.wantErr) {
				t.Errorf("MoveFolder (-want +got):\n%s\nerror = %v, want %v", diff, err, tc.wantErr)
			}
			if diff := cmp.Diff(tc.wantSent, m.sent); diff != "" {
				t.Errorf("tuples (-want +got):\n%s", diff)
			}
		})
	}
}

func TestFolderDeleter(t *testing.T) {
	type deleteCase struct {
		setup   func(m *folderMocks)
		wantErr error
	}
	boom := errors.New("boom")
	tests := map[string]deleteCase{
		"deleted": {setup: func(m *folderMocks) {
			gomock.InOrder(
				m.allowOn("f1", "tenant.folder.delete"),
				m.write(nil),
				m.items.EXPECT().FindItem(gomock.Any(), keyOf("f1")).Return(found("f1"), nil),
				m.items.EXPECT().DeleteItem(gomock.Any(), "t1", "f1").Return(nil),
				m.activities.EXPECT().Record(gomock.Any(), activity("folder.delete", "f1")),
			)
		}},
		"refused": {wantErr: apperror.ErrPermissionDenied, setup: func(m *folderMocks) {
			m.authorizer.EXPECT().AuthorizeItem(gomock.Any(), "tok", keyOf("f1"), gomock.Any()).Return(nil, apperror.ErrPermissionDenied)
		}},
		"deleted meanwhile: no second event": {wantErr: apperror.ErrNotFound, setup: func(m *folderMocks) {
			m.allowOn("f1", "tenant.folder.delete")
			m.write(nil)
			m.items.EXPECT().FindItem(gomock.Any(), keyOf("f1")).Return(nil, nil)
		}},
		"the store is down": {wantErr: apperror.ErrUnavailable, setup: func(m *folderMocks) {
			m.allowOn("f1", "tenant.folder.delete")
			m.write(nil)
			m.items.EXPECT().FindItem(gomock.Any(), keyOf("f1")).Return(found("f1"), nil)
			m.items.EXPECT().DeleteItem(gomock.Any(), "t1", "f1").Return(boom)
		}},
		"not kept: no event": {wantErr: apperror.ErrUnavailable, setup: func(m *folderMocks) {
			m.allowOn("f1", "tenant.folder.delete")
			m.write(apperror.ErrUnavailable)
			m.items.EXPECT().FindItem(gomock.Any(), keyOf("f1")).Return(found("f1"), nil)
			m.items.EXPECT().DeleteItem(gomock.Any(), "t1", "f1").Return(nil)
		}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			m := newFolderMocks(gomock.NewController(t))
			tc.setup(m)

			err := service.NewFolderDeleterService(m.authorizer, m.guard, m.activities).DeleteFolder(context.Background(),
				input.FolderDeleter{Token: "tok", TenantID: "t1", FolderID: "f1"})

			if !errors.Is(err, tc.wantErr) || m.sent != nil {
				t.Errorf("DeleteFolder = %v, want %v, and no tuple: %v", err, tc.wantErr, m.sent)
			}
		})
	}
}
