package output

// AccessLoader counts what usecase.AccessLoader.LoadAccess read and sent.
type AccessLoader struct {
	PlatformAdmins int
	Tenants        int
	Memberships    int
	// Items are the folders and documents.
	Items  int
	Tuples int
}
