package slog_test

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"maps"
	"testing"

	"github.com/vuhn/harness-engineering-demo/api/internal/domain/model"
	activitylog "github.com/vuhn/harness-engineering-demo/api/internal/infrastructure/slog"
)

func TestRecord(t *testing.T) {
	type recordCase struct {
		activity model.Activity
		want     map[string]any
	}
	tests := map[string]recordCase{
		"of no tenant": {activity: model.Activity{ActorID: "a", Action: model.ActionUserCreate, TargetID: "u"},
			want: map[string]any{"level": "INFO", "msg": "activity", "actor_id": "a", "action": "user.create", "target_id": "u"}},
		"of a tenant": {activity: model.Activity{ActorID: "a", Action: "x", TargetID: "u", TenantID: "t"},
			want: map[string]any{"level": "INFO", "msg": "activity", "actor_id": "a", "action": "x", "target_id": "u", "tenant_id": "t"}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			var out bytes.Buffer

			activitylog.NewActivityRecorder(slog.New(slog.NewJSONHandler(&out, nil))).Record(context.Background(), tc.activity)

			var got map[string]any
			if err := json.Unmarshal(out.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			delete(got, "time")
			if !maps.Equal(got, tc.want) {
				t.Errorf("record = %v, want %v", got, tc.want)
			}
		})
	}
}
