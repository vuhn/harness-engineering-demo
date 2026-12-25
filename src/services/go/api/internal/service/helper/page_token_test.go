package helper_test

import (
	"encoding/base64"
	"errors"
	"testing"

	"github.com/vuhn/harness-engineering-demo/api/internal/apperror"
	"github.com/vuhn/harness-engineering-demo/api/internal/domain/model"
	"github.com/vuhn/harness-engineering-demo/api/internal/service/helper"
)

func TestDecodePageToken(t *testing.T) {
	type tokenCase struct {
		token    string
		wantText string
		wantID   string
		wantErr  error
	}
	const id = "00000002-0000-4000-8000-000000000001"
	raw := func(s string) string { return base64.RawURLEncoding.EncodeToString([]byte(s)) }
	invalid := tokenCase{wantErr: apperror.ErrInvalidInput}
	refused := func(token string) tokenCase { c := invalid; c.token = token; return c }

	tests := map[string]tokenCase{
		"the first page":    {},
		"an encoded key":    {token: helper.EncodePageToken(`Ünï "quoted" <name>`, id), wantText: `Ünï "quoted" <name>`, wantID: id},
		"not base64":        refused("%%%"),
		"not json":          refused(raw("acme")),
		"one value":         refused(raw(`["acme"]`)),
		"three values":      refused(raw(`["acme","` + id + `","x"]`)),
		"not an id":         refused(raw(`["acme","1"]`)),
		"a NUL in the text": refused(raw(`["a\u0000","` + id + `"]`)),
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			text, gotID, err := helper.DecodePageToken(tc.token)

			if text != tc.wantText || gotID != tc.wantID || !errors.Is(err, tc.wantErr) {
				t.Errorf("DecodePageToken = %q, %q, %v", text, gotID, err)
			}
		})
	}
}

func TestDecodeItemPageToken(t *testing.T) {
	type tokenCase struct {
		token   string
		want    model.ItemCursor
		wantErr error
	}
	const id = "00000004-0000-4000-8000-000000000001"
	raw := func(s string) string { return base64.RawURLEncoding.EncodeToString([]byte(s)) }
	folder := model.ItemCursor{Kind: model.ItemFolder, Name: `Ünï "quoted" <name>`, ID: id}
	document := model.ItemCursor{Kind: model.ItemDocument, Name: "a.md", ID: id}
	tests := map[string]tokenCase{
		"the first page":    {},
		"after a folder":    {token: helper.EncodeItemPageToken(folder), want: folder},
		"after a document":  {token: helper.EncodeItemPageToken(document), want: document},
		"not base64":        {token: "%%%", wantErr: apperror.ErrInvalidInput},
		"a tenant's token":  {token: helper.EncodePageToken("acme", id), wantErr: apperror.ErrInvalidInput},
		"an unknown kind":   {token: raw(`["root","root","` + id + `"]`), wantErr: apperror.ErrInvalidInput},
		"not an id":         {token: raw(`["folder","a","1"]`), wantErr: apperror.ErrInvalidInput},
		"a NUL in the name": {token: raw(`["folder","a\u0000","` + id + `"]`), wantErr: apperror.ErrInvalidInput},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			got, err := helper.DecodeItemPageToken(tc.token)

			if got != tc.want || !errors.Is(err, tc.wantErr) {
				t.Errorf("DecodeItemPageToken = %+v, %v, want %+v, %v", got, err, tc.want, tc.wantErr)
			}
		})
	}
}
