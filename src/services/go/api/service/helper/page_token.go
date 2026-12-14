package helper

import (
	"encoding/base64"
	"encoding/json"
	"regexp"
	"strings"

	"github.com/vuhn/harness-engineering-demo/api/internal/apperror"
)

// A page token is the sort key of the last record of a page. It is opaque to the
// caller and not signed: what it can name, the caller may list anyway.

var recordID = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

var errPageToken = apperror.ErrInvalidInput.WithMessage("invalid page token")

// EncodePageToken makes the token of a page that ends at the record with this
// sort text and ID.
func EncodePageToken(sortText, id string) string {
	raw, _ := json.Marshal([2]string{sortText, id}) // two strings always encode
	return base64.RawURLEncoding.EncodeToString(raw)
}

// DecodePageToken reads a token of EncodePageToken. An empty one is the first
// page: both values are empty. Anything else it did not make is invalid input,
// refused here so that the store never gets a value it rejects.
func DecodePageToken(token string) (sortText, id string, err error) {
	if token == "" {
		return "", "", nil
	}
	raw, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil {
		return "", "", errPageToken
	}
	var key []string
	if json.Unmarshal(raw, &key) != nil || len(key) != 2 || strings.ContainsRune(key[0], 0) || !recordID.MatchString(key[1]) {
		return "", "", errPageToken
	}
	return key[0], key[1], nil
}
