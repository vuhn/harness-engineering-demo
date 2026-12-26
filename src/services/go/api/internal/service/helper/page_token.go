package helper

import (
	"encoding/base64"
	"encoding/json"
	"regexp"
	"slices"
	"strings"

	"github.com/vuhn/harness-engineering-demo/api/internal/apperror"
	"github.com/vuhn/harness-engineering-demo/api/internal/domain/model"
)

// A page token is the sort key of the last record of a page. It is opaque to the
// caller and not signed: what it can name, the caller may list anyway.

var recordID = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

var errPageToken = apperror.ErrInvalidInput.WithMessage("invalid page token")

// EncodePageToken makes the token of a page that ends at the record with this
// sort text and ID.
func EncodePageToken(sortText, id string) string { return encodeToken(sortText, id) }

// DecodePageToken reads a token of EncodePageToken. An empty one is the first
// page: both values are empty. Anything else it did not make is invalid input,
// refused here so that the store never gets a value it rejects.
func DecodePageToken(token string) (sortText, id string, err error) {
	if token == "" {
		return "", "", nil
	}
	key, ok := decodeToken(token, 2)
	if !ok || !recordID.MatchString(key[1]) {
		return "", "", errPageToken
	}
	return key[0], key[1], nil
}

// EncodeItemPageToken makes the token of a page of items that ends there.
func EncodeItemPageToken(c model.ItemCursor) string {
	return encodeToken(string(c.Kind), c.Name, c.ID)
}

// DecodeItemPageToken reads a token of EncodeItemPageToken, like DecodePageToken.
func DecodeItemPageToken(token string) (model.ItemCursor, error) {
	if token == "" {
		return model.ItemCursor{}, nil
	}
	key, ok := decodeToken(token, 3)
	if !ok || !recordID.MatchString(key[2]) {
		return model.ItemCursor{}, errPageToken
	}
	cursor := model.ItemCursor{Kind: model.ItemKind(key[0]), Name: key[1], ID: key[2]}
	if cursor.Kind != model.ItemFolder && cursor.Kind != model.ItemDocument {
		return model.ItemCursor{}, errPageToken
	}
	return cursor, nil
}

func encodeToken(key ...string) string {
	raw, _ := json.Marshal(key) // strings always encode
	return base64.RawURLEncoding.EncodeToString(raw)
}

// decodeToken returns the strings of a token of that many, none with a NUL.
func decodeToken(token string, length int) ([]string, bool) {
	raw, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil {
		return nil, false
	}
	var key []string
	if json.Unmarshal(raw, &key) != nil || len(key) != length {
		return nil, false
	}
	return key, !slices.ContainsFunc(key, func(s string) bool { return strings.ContainsRune(s, 0) })
}
