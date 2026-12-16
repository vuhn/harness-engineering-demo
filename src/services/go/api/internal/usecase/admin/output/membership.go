package output

// Member is a user in a tenant.
type Member struct {
	UserID      string
	Username    string
	DisplayName string
	UserStatus  string
	Role        string
}

// MemberLister is the output of admin.MemberLister.ListTenantMembers.
type MemberLister struct {
	Members []Member
	// NextPageToken is empty on the last page.
	NextPageToken string
}

// MemberAdder is the output of admin.MemberAdder.AddMember.
type MemberAdder struct {
	Member
}

// MemberRoleChanger is the output of admin.MemberRoleChanger.ChangeMemberRole.
type MemberRoleChanger struct {
	Member
}
