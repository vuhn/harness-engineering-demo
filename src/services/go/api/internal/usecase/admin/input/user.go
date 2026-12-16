package input

// UserLister is the input of admin.UserLister.ListUsers.
type UserLister struct {
	// Token of the caller; empty when none was sent.
	Token string
	// Query is part of a username or display name, taken literally; empty lists
	// all. The store holds no NUL.
	Query string `validate:"max=200,excludesall=\x00"`
	// PlatformAdmin keeps only the platform admins or only the others; nil
	// lists both.
	PlatformAdmin *bool
	// PageSize 0 means 50.
	PageSize int `validate:"gte=0,lte=100"`
	// PageToken of the previous page; empty for the first one.
	PageToken string `validate:"max=2048"`
}

// UserViewer is the input of admin.UserViewer.GetUser.
type UserViewer struct {
	// Token of the caller; empty when none was sent.
	Token  string
	UserID string `validate:"required,uuid_rfc4122"`
}

// UserCreator is the input of admin.UserCreator.CreateUser.
type UserCreator struct {
	// Token of the caller; empty when none was sent.
	Token string
	// The limits are characters, as the store counts them.
	Username    string `validate:"required,min=3,max=64,excludesall=\x00"`
	DisplayName string `validate:"required,max=200,excludesall=\x00"`
	Password    string `validate:"required,min=12,max=128,excludesall=\x00"`
}

// UserEditor is the input of admin.UserEditor.EditUser.
type UserEditor struct {
	// Token of the caller; empty when none was sent.
	Token       string
	UserID      string `validate:"required,uuid_rfc4122"`
	DisplayName string `validate:"required,max=200,excludesall=\x00"`
}

// UserDeactivator is the input of admin.UserDeactivator.DeactivateUser.
type UserDeactivator struct {
	// Token of the caller; empty when none was sent.
	Token  string
	UserID string `validate:"required,uuid_rfc4122"`
}

// UserReactivator is the input of admin.UserReactivator.ReactivateUser.
type UserReactivator struct {
	// Token of the caller; empty when none was sent.
	Token  string
	UserID string `validate:"required,uuid_rfc4122"`
}
