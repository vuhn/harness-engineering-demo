package helper_test

import (
	"context"
	"errors"
	"testing"

	"go.uber.org/mock/gomock"

	"github.com/vuhn/harness-engineering-demo/api/internal/apperror"
	"github.com/vuhn/harness-engineering-demo/api/internal/domain/gateway"
	gatewaymocks "github.com/vuhn/harness-engineering-demo/api/internal/domain/gateway/mocks"
	"github.com/vuhn/harness-engineering-demo/api/internal/domain/model"
	"github.com/vuhn/harness-engineering-demo/api/internal/service/helper"
)

func TestAccessWriteGuard(t *testing.T) {
	type guardMocks struct {
		work   *gatewaymocks.MockUnitOfWork
		writer *gatewaymocks.MockAccessWriter
	}
	type guardCase struct {
		change    *model.AccessChange
		changeErr error
		setup     func(m guardMocks)
		wantErr   error
		// wantKept is whether the unit of work was told to keep the change
		wantKept bool
	}
	locks := model.Locks{Access: model.AccessLockShared, TenantID: "t1"}
	change := model.AccessChange{Writes: []model.AccessTuple{{UserID: "u1", Relation: model.RelationMember}}}
	var kept bool
	// run plays the unit of work: it keeps the change when fn succeeds, and
	// answers commitErr for that commit
	run := func(m guardMocks, commitErr error) {
		m.work.EXPECT().Do(gomock.Any(), locks, gomock.Any()).DoAndReturn(
			func(ctx context.Context, _ model.Locks, fn func(context.Context, gateway.Repositories) error) error {
				if err := fn(ctx, gateway.Repositories{}); err != nil {
					return err
				}
				kept = true
				return commitErr
			})
	}
	down := errors.New("down")
	tests := map[string]guardCase{
		"sends, then keeps": {change: &change, wantKept: true, setup: func(m guardMocks) {
			run(m, nil)
			m.writer.EXPECT().Apply(gomock.Any(), change).Return(nil)
		}},
		"no tuples to send": {wantKept: true, setup: func(m guardMocks) { run(m, nil) }},
		"the change is refused": {change: &change, changeErr: apperror.ErrNotFound, wantErr: apperror.ErrNotFound,
			setup: func(m guardMocks) { run(m, nil) }},
		"the store fails in the change": {changeErr: down, wantErr: apperror.ErrUnavailable,
			setup: func(m guardMocks) { run(m, nil) }},
		"sending fails": {change: &change, wantErr: apperror.ErrUnavailable, setup: func(m guardMocks) {
			run(m, nil)
			m.writer.EXPECT().Apply(gomock.Any(), change).Return(down)
		}},
		"keeping fails": {change: &change, wantKept: true, wantErr: apperror.ErrUnavailable, setup: func(m guardMocks) {
			run(m, down)
			m.writer.EXPECT().Apply(gomock.Any(), change).Return(nil)
		}},
		"the tenant cannot be locked": {change: &change, wantErr: apperror.ErrNotFound, setup: func(m guardMocks) {
			m.work.EXPECT().Do(gomock.Any(), locks, gomock.Any()).Return(apperror.ErrNotFound)
		}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			m := guardMocks{work: gatewaymocks.NewMockUnitOfWork(ctrl), writer: gatewaymocks.NewMockAccessWriter(ctrl)}
			tc.setup(m)
			kept = false

			err := helper.NewUnitAccessWriteGuard(m.work, m.writer).Write(context.Background(), locks,
				func(context.Context, gateway.Repositories) (*model.AccessChange, error) {
					return tc.change, tc.changeErr
				})

			if !errors.Is(err, tc.wantErr) || kept != tc.wantKept {
				t.Errorf("Write = %v, kept %v, want %v, kept %v", err, kept, tc.wantErr, tc.wantKept)
			}
		})
	}
}

func TestAccessWriteGuardWritesWhenTheCallerGoesAway(t *testing.T) {
	ctrl := gomock.NewController(t)
	work, writer := gatewaymocks.NewMockUnitOfWork(ctrl), gatewaymocks.NewMockAccessWriter(ctrl)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	work.EXPECT().Do(gomock.Any(), model.Locks{}, gomock.Any()).DoAndReturn(
		func(ctx context.Context, _ model.Locks, fn func(context.Context, gateway.Repositories) error) error {
			return fn(ctx, gateway.Repositories{})
		})
	var sent error
	writer.EXPECT().Apply(gomock.Any(), model.AccessChange{}).DoAndReturn(
		func(ctx context.Context, _ model.AccessChange) error {
			sent = ctx.Err()
			return sent
		})

	err := helper.NewUnitAccessWriteGuard(work, writer).Write(ctx, model.Locks{},
		func(context.Context, gateway.Repositories) (*model.AccessChange, error) {
			return &model.AccessChange{}, nil
		})

	if err != nil || sent != nil {
		t.Errorf("Write = %v, context of the write = %v, want both nil", err, sent)
	}
}
