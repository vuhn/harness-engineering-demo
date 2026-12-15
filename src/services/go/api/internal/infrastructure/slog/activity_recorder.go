// Package slog writes the activity log as structured log records.
package slog

import (
	"context"
	"log/slog"

	"github.com/vuhn/harness-engineering-demo/api/internal/domain/gateway"
	"github.com/vuhn/harness-engineering-demo/api/internal/domain/model"
)

// ActivityRecorder implements gateway.ActivityRecorder with one "activity"
// record per change. The logger's handler adds the request ID from the context.
type ActivityRecorder struct {
	logger *slog.Logger
}

var _ gateway.ActivityRecorder = (*ActivityRecorder)(nil)

// NewActivityRecorder returns a recorder that writes to the logger.
func NewActivityRecorder(logger *slog.Logger) *ActivityRecorder {
	return &ActivityRecorder{logger: logger}
}

// Record implements gateway.ActivityRecorder.
func (r *ActivityRecorder) Record(ctx context.Context, activity model.Activity) {
	attrs := []slog.Attr{
		slog.String("actor_id", activity.ActorID),
		slog.String("action", string(activity.Action)),
		slog.String("target_id", activity.TargetID),
	}
	if activity.TenantID != "" {
		attrs = append(attrs, slog.String("tenant_id", activity.TenantID))
	}
	r.logger.LogAttrs(ctx, slog.LevelInfo, "activity", attrs...)
}
