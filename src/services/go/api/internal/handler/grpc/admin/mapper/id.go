package mapper

import "strings"

// canonicalID is the one spelling of an ID, the one Postgres returns. Postgres
// reads an ID as a UUID, in any case, but OpenFGA compares its text: a tuple
// built from another spelling names another object.
func canonicalID(id string) string { return strings.ToLower(id) }
