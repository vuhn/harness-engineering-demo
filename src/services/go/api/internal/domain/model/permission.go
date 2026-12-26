package model

// Permission is a permission key of docs/permissions-list.md, which is also the
// name of its relation in openfga/model.fga.
type Permission string

// The permissions the service checks.
const (
	PermissionPlatformTenantList          Permission = "platform.tenant.list"
	PermissionPlatformTenantView          Permission = "platform.tenant.view"
	PermissionPlatformTenantCreate        Permission = "platform.tenant.create"
	PermissionPlatformTenantEdit          Permission = "platform.tenant.edit"
	PermissionPlatformTenantAssistantEdit Permission = "platform.tenant.assistant.edit"
	PermissionPlatformTenantSuspend       Permission = "platform.tenant.suspend"
	PermissionPlatformTenantReactivate    Permission = "platform.tenant.reactivate"
	PermissionPlatformTenantDelete        Permission = "platform.tenant.delete"
	PermissionPlatformMembershipCreate    Permission = "platform.membership.create"
	PermissionPlatformMembershipEdit      Permission = "platform.membership.edit"
	PermissionPlatformMembershipDelete    Permission = "platform.membership.delete"
	PermissionPlatformUserList            Permission = "platform.user.list"
	PermissionPlatformUserView            Permission = "platform.user.view"
	PermissionPlatformUserCreate          Permission = "platform.user.create"
	PermissionPlatformUserEdit            Permission = "platform.user.edit"
	PermissionPlatformUserDeactivate      Permission = "platform.user.deactivate"
	PermissionPlatformUserReactivate      Permission = "platform.user.reactivate"
	PermissionPlatformAdminGrant          Permission = "platform.admin.grant"
	PermissionPlatformAdminRevoke         Permission = "platform.admin.revoke"

	// PermissionTenantProfileView is the view key of a tenant: who lacks it is
	// told that there is no such tenant.
	PermissionTenantProfileView Permission = "tenant.profile.view"

	PermissionTenantFolderCreate Permission = "tenant.folder.create"
	PermissionTenantFolderEdit   Permission = "tenant.folder.edit"
	PermissionTenantFolderMove   Permission = "tenant.folder.move"
	PermissionTenantFolderDelete Permission = "tenant.folder.delete"

	// The view keys of the items: who lacks it is told that there is no such item.
	PermissionTenantFolderView   Permission = "tenant.folder.view"
	PermissionTenantDocumentView Permission = "tenant.document.view"
)
