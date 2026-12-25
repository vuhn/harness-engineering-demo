package mapper

import "strings"

// canonicalID is the one spelling of an ID, the one Postgres returns. OpenFGA
// compares IDs as text: a tuple built from another spelling names another object.
func canonicalID(id string) string { return strings.ToLower(id) }
