package model

// Action names a successful change, for the activity log.
type Action string

// The actions.
const (
	ActionTenantCreate        Action = "tenant.create"
	ActionTenantEdit          Action = "tenant.edit"
	ActionTenantAssistantEdit Action = "tenant.set_assistant"
	ActionTenantSuspend       Action = "tenant.suspend"
	ActionTenantReactivate    Action = "tenant.reactivate"
	ActionTenantDelete        Action = "tenant.delete"
	ActionMembershipCreate    Action = "membership.create"
	ActionMembershipEdit      Action = "membership.edit"
	ActionMembershipDelete    Action = "membership.delete"

	ActionUserCreate Action = "user.create"
	ActionUserEdit   Action = "user.edit"

	ActionUserDeactivate Action = "user.deactivate"
	ActionUserReactivate Action = "user.reactivate"

	ActionFolderCreate Action = "folder.create"
	ActionFolderEdit   Action = "folder.edit"
	ActionFolderMove   Action = "folder.move"
	ActionFolderDelete Action = "folder.delete"

	ActionPlatformAdminGrant  Action = "platform_admin.grant"
	ActionPlatformAdminRevoke Action = "platform_admin.revoke"
)

// Activity is one successful change: who did what to which record. It carries no
// names, passwords or tokens.
type Activity struct {
	ActorID  string
	Action   Action
	TargetID string
	// TenantID is empty for a change of no tenant.
	TenantID string
}
