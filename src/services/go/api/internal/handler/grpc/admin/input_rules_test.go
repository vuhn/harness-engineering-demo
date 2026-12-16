package admin_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/vuhn/harness-engineering-demo/api/internal/apperror"
	"github.com/vuhn/harness-engineering-demo/api/internal/handler/grpc/helper"
	"github.com/vuhn/harness-engineering-demo/api/internal/usecase/admin/input"
)

// The rules declared on the inputs, as the validator the server injects reads them.
func TestInputRules(t *testing.T) {
	type ruleCase struct {
		in      any
		wantErr error
	}
	invalid := apperror.ErrInvalidInput
	tests := map[string]ruleCase{
		"nothing set":      {in: input.TenantLister{}},
		"a grant":          {in: input.PlatformAdminGranter{UserID: "00000001-0000-4000-8000-00000000000a"}},
		"a revoke":         {in: input.PlatformAdminRevoker{UserID: "00000001-0000-4000-8000-00000000000a"}},
		"revoke of x":      {in: input.PlatformAdminRevoker{UserID: "x"}, wantErr: invalid},
		"a deactivation":   {in: input.UserDeactivator{UserID: "00000001-0000-4000-8000-00000000000a"}},
		"deactivate x":     {in: input.UserDeactivator{UserID: "x"}, wantErr: invalid},
		"a reactivation":   {in: input.UserReactivator{UserID: "00000001-0000-4000-8000-00000000000a"}},
		"reactivate x":     {in: input.UserReactivator{UserID: "x"}, wantErr: invalid},
		"grant of x":       {in: input.PlatformAdminGranter{UserID: "x"}, wantErr: invalid},
		"members of":       {in: input.MemberLister{TenantID: "00000002-0000-4000-8000-00000000000A", PageSize: 100}},
		"members page 101": {in: input.MemberLister{TenantID: "00000002-0000-4000-8000-00000000000A", PageSize: 101}, wantErr: invalid},
		"members of x":     {in: input.MemberLister{TenantID: "x"}, wantErr: invalid},
		"add an admin":     {in: input.MemberAdder{TenantID: "00000002-0000-4000-8000-00000000000A", UserID: "00000002-0000-4000-8000-00000000000A", Role: "tenant_admin"}},
		"add custom":       {in: input.MemberAdder{TenantID: "00000002-0000-4000-8000-00000000000A", UserID: "00000002-0000-4000-8000-00000000000A", Role: "custom"}, wantErr: invalid},
		"add without role": {in: input.MemberAdder{TenantID: "00000002-0000-4000-8000-00000000000A", UserID: "00000002-0000-4000-8000-00000000000A"}, wantErr: invalid},
		"add to x":         {in: input.MemberAdder{TenantID: "x", UserID: "00000002-0000-4000-8000-00000000000A", Role: "member"}, wantErr: invalid},
		"change to member": {in: input.MemberRoleChanger{TenantID: "00000002-0000-4000-8000-00000000000A", UserID: "00000002-0000-4000-8000-00000000000A", Role: "member"}},
		"change to custom": {in: input.MemberRoleChanger{TenantID: "00000002-0000-4000-8000-00000000000A", UserID: "00000002-0000-4000-8000-00000000000A", Role: "custom"}, wantErr: invalid},
		"change of x":      {in: input.MemberRoleChanger{TenantID: "00000002-0000-4000-8000-00000000000A", UserID: "x", Role: "member"}, wantErr: invalid},
		"a removal":        {in: input.MemberRemover{TenantID: "00000002-0000-4000-8000-00000000000A", UserID: "00000002-0000-4000-8000-00000000000A"}},
		"removal of x":     {in: input.MemberRemover{TenantID: "00000002-0000-4000-8000-00000000000A", UserID: "x"}, wantErr: invalid},
		"a suspend":        {in: input.TenantSuspender{TenantID: "00000002-0000-4000-8000-00000000000A"}},
		"suspend of x":     {in: input.TenantSuspender{TenantID: "x"}, wantErr: invalid},
		"a reactivate":     {in: input.TenantReactivator{TenantID: "00000002-0000-4000-8000-00000000000A"}},
		"reactivate of x":  {in: input.TenantReactivator{TenantID: "x"}, wantErr: invalid},
		"a delete":         {in: input.TenantDeleter{TenantID: "00000002-0000-4000-8000-00000000000A", ConfirmName: "Acme"}},
		"delete unnamed":   {in: input.TenantDeleter{TenantID: "00000002-0000-4000-8000-00000000000A"}, wantErr: invalid},
		"delete name 201":  {in: input.TenantDeleter{TenantID: "00000002-0000-4000-8000-00000000000A", ConfirmName: strings.Repeat("a", 201)}, wantErr: invalid},
		"delete of x":      {in: input.TenantDeleter{TenantID: "x", ConfirmName: "Acme"}, wantErr: invalid},
		"a new name":       {in: input.TenantRenamer{TenantID: "00000002-0000-4000-8000-00000000000A", Name: strings.Repeat("é", 200)}},
		"new name 201":     {in: input.TenantRenamer{TenantID: "00000002-0000-4000-8000-00000000000A", Name: strings.Repeat("a", 201)}, wantErr: invalid},
		"new name empty":   {in: input.TenantRenamer{TenantID: "00000002-0000-4000-8000-00000000000A"}, wantErr: invalid},
		"new name NUL":     {in: input.TenantRenamer{TenantID: "00000002-0000-4000-8000-00000000000A", Name: "a\x00"}, wantErr: invalid},
		"rename no tenant": {in: input.TenantRenamer{Name: "a"}, wantErr: invalid},
		"assistant off":    {in: input.TenantAssistantSetter{TenantID: "00000002-0000-4000-8000-00000000000A"}},
		"assistant of x":   {in: input.TenantAssistantSetter{TenantID: "x"}, wantErr: invalid},
		"new tenant":       {in: input.TenantCreator{Name: strings.Repeat("é", 200), AdminUserID: "00000001-0000-4000-8000-00000000000A"}},
		"tenant name 201":  {in: input.TenantCreator{Name: strings.Repeat("a", 201), AdminUserID: "00000001-0000-4000-8000-00000000000A"}, wantErr: invalid},
		"no tenant name":   {in: input.TenantCreator{AdminUserID: "00000001-0000-4000-8000-00000000000A"}, wantErr: invalid},
		"tenant name NUL":  {in: input.TenantCreator{Name: "a\x00", AdminUserID: "00000001-0000-4000-8000-00000000000A"}, wantErr: invalid},
		"no admin user":    {in: input.TenantCreator{Name: "a"}, wantErr: invalid},
		"status active":    {in: input.TenantLister{Status: "active"}},
		"status suspended": {in: input.TenantLister{Status: "suspended"}},
		"status deleted":   {in: input.TenantLister{Status: "deleted"}, wantErr: invalid},
		"page size 100":    {in: input.TenantLister{PageSize: 100}},
		"page size 101":    {in: input.TenantLister{PageSize: 101}, wantErr: invalid},
		"page size -1":     {in: input.TenantLister{PageSize: -1}, wantErr: invalid},
		"token 2048":       {in: input.TenantLister{PageToken: strings.Repeat("a", 2048)}},
		"token 2049":       {in: input.TenantLister{PageToken: strings.Repeat("a", 2049)}, wantErr: invalid},
		"a tenant id":      {in: input.TenantViewer{TenantID: "00000002-0000-4000-8000-00000000000A"}},
		"no tenant id":     {in: input.TenantViewer{}, wantErr: invalid},
		"not a tenant id":  {in: input.TenantViewer{TenantID: "acme"}, wantErr: invalid},
		"a user id":        {in: input.UserViewer{UserID: "00000001-0000-4000-8000-00000000000A"}},
		"no user id":       {in: input.UserViewer{}, wantErr: invalid},
		"not a user id":    {in: input.UserViewer{UserID: "ann"}, wantErr: invalid},
		"shortest user":    {in: newUser("abc", "A", strings.Repeat("p", 12))},
		"longest user":     {in: newUser(strings.Repeat("é", 64), strings.Repeat("é", 200), strings.Repeat("é", 128))},
		"username 2":       {in: newUser("ab", "A", strings.Repeat("p", 12)), wantErr: invalid},
		"username 65":      {in: newUser(strings.Repeat("a", 65), "A", strings.Repeat("p", 12)), wantErr: invalid},
		"username NUL":     {in: newUser("abc\x00", "A", strings.Repeat("p", 12)), wantErr: invalid},
		"no display name":  {in: newUser("abc", "", strings.Repeat("p", 12)), wantErr: invalid},
		"display 201":      {in: newUser("abc", strings.Repeat("a", 201), strings.Repeat("p", 12)), wantErr: invalid},
		"display NUL":      {in: newUser("abc", "A\x00", strings.Repeat("p", 12)), wantErr: invalid},
		"password 11":      {in: newUser("abc", "A", strings.Repeat("p", 11)), wantErr: invalid},
		"password 129":     {in: newUser("abc", "A", strings.Repeat("p", 129)), wantErr: invalid},
		"password NUL":     {in: newUser("abc", "A", strings.Repeat("p", 12)+"\x00"), wantErr: invalid},
		"a rename":         {in: input.UserEditor{UserID: "00000001-0000-4000-8000-00000000000A", DisplayName: strings.Repeat("é", 200)}},
		"rename to empty":  {in: input.UserEditor{UserID: "00000001-0000-4000-8000-00000000000A"}, wantErr: invalid},
		"rename to 201":    {in: input.UserEditor{UserID: "00000001-0000-4000-8000-00000000000A", DisplayName: strings.Repeat("a", 201)}, wantErr: invalid},
		"rename with NUL":  {in: input.UserEditor{UserID: "00000001-0000-4000-8000-00000000000A", DisplayName: "A\x00"}, wantErr: invalid},
		"rename of no id":  {in: input.UserEditor{UserID: "ann", DisplayName: "A"}, wantErr: invalid},
		"no user filter":   {in: input.UserLister{}},
		"query 200":        {in: input.UserLister{Query: strings.Repeat("é", 200)}},
		"query 201":        {in: input.UserLister{Query: strings.Repeat("a", 201)}, wantErr: invalid},
		"query with NUL":   {in: input.UserLister{Query: "a\x00"}, wantErr: invalid},
		"user page 101":    {in: input.UserLister{PageSize: 101}, wantErr: invalid},
		"user token 2049":  {in: input.UserLister{PageToken: strings.Repeat("a", 2049)}, wantErr: invalid},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			err := helper.NewStructValidator().Validate(context.Background(), tc.in)

			if !errors.Is(err, tc.wantErr) {
				t.Errorf("err = %v, want %v", err, tc.wantErr)
			}
		})
	}
}

func newUser(username, displayName, password string) input.UserCreator {
	return input.UserCreator{Username: username, DisplayName: displayName, Password: password}
}
