package openfga

import (
	"context"
	"errors"
	"time"

	"github.com/openfga/go-sdk/client"

	"github.com/vuhn/harness-engineering-demo/api/internal/domain/gateway"
	"github.com/vuhn/harness-engineering-demo/api/internal/domain/model"
)

const (
	// OpenFGA accepts this many tuples in one Write by default.
	maxTuplesPerWrite = 100
	writeTimeout      = 3 * time.Second
)

// AccessWriter implements gateway.AccessWriter.
type AccessWriter struct {
	client *client.OpenFgaClient
}

var _ gateway.AccessWriter = (*AccessWriter)(nil)

// NewAccessWriter returns a writer on the store of the client.
func NewAccessWriter(c *client.OpenFgaClient) *AccessWriter {
	return &AccessWriter{client: c}
}

// Apply implements gateway.AccessWriter. A change of at most 100 tuples is one
// Write, so it is applied whole or not at all. A larger one sends its deletes
// first: stopping part way then leaves less access, not more.
func (w *AccessWriter) Apply(ctx context.Context, change model.AccessChange) error {
	writes := make([]client.ClientTupleKey, 0, len(change.Writes))
	for _, t := range change.Writes {
		user, object, err := format(t)
		if err != nil {
			return err
		}
		writes = append(writes, client.ClientTupleKey{User: user, Relation: string(t.Relation), Object: object})
	}
	deletes := make([]client.ClientTupleKeyWithoutCondition, 0, len(change.Deletes))
	for _, t := range change.Deletes {
		user, object, err := format(t)
		if err != nil {
			return err
		}
		deletes = append(deletes, client.ClientTupleKeyWithoutCondition{User: user, Relation: string(t.Relation), Object: object})
	}
	for len(writes)+len(deletes) > 0 {
		var request client.ClientWriteRequest
		n := min(len(deletes), maxTuplesPerWrite)
		request.Deletes, deletes = deletes[:n], deletes[n:]
		m := min(len(writes), maxTuplesPerWrite-n)
		request.Writes, writes = writes[:m], writes[m:]
		if err := w.write(ctx, request); err != nil {
			return err
		}
	}
	return nil
}

func (w *AccessWriter) write(ctx context.Context, request client.ClientWriteRequest) error {
	ctx, cancel := context.WithTimeout(ctx, writeTimeout)
	defer cancel()
	// without these, one tuple already there or already gone rejects the whole call
	_, err := w.client.Write(ctx).Body(request).Options(client.ClientWriteOptions{
		Conflict: client.ClientWriteConflictOptions{
			OnDuplicateWrites: client.CLIENT_WRITE_REQUEST_ON_DUPLICATE_WRITES_IGNORE,
			OnMissingDeletes:  client.CLIENT_WRITE_REQUEST_ON_MISSING_DELETES_IGNORE,
		},
	}).Execute()
	return err
}

// format returns the OpenFGA names of the tuple's subject and object. A tuple
// that names no subject, or two, is refused: it must never become every user.
func format(t model.AccessTuple) (user, object string, err error) {
	linked := t.Subject != model.Object{}
	switch {
	case t.EveryUser && t.UserID == "" && !linked:
		user = "user:*"
	case !t.EveryUser && t.UserID != "" && t.UserID != "*" && !linked:
		user = "user:" + t.UserID
	case !t.EveryUser && t.UserID == "" && t.Subject.Type != "" && t.Subject.ID != "" && t.Subject.ID != "*":
		user = string(t.Subject.Type) + ":" + t.Subject.ID
	default:
		return "", "", errors.New("openfga: a tuple names one user, every user or one object")
	}
	return user, string(t.Object.Type) + ":" + t.Object.ID, nil
}
