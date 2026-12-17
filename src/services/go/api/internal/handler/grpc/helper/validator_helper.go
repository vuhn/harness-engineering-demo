package helper

import (
	"context"
	"errors"
	"fmt"

	"github.com/go-playground/validator/v10"

	"github.com/vuhn/harness-engineering-demo/api/internal/apperror"
)

// Validator checks the shape of a usecase input before the usecase runs.
// Handlers hold this interface; the composition root injects the implementation.
type Validator interface {
	// Validate returns nil, or apperror.ErrInvalidInput with the failed rule.
	Validate(ctx context.Context, v any) error
}

// StructValidator implements Validator with go-playground/validator, reading
// the `validate:"..."` tags declared on the usecase input types.
type StructValidator struct {
	v *validator.Validate
}

// NewStructValidator builds the validator. Call it once, in the composition root.
func NewStructValidator() *StructValidator {
	return &StructValidator{v: validator.New(validator.WithRequiredStructEnabled())}
}

// Validate implements Validator.
func (s *StructValidator) Validate(ctx context.Context, v any) error {
	err := s.v.StructCtx(ctx, v)
	if err == nil {
		return nil
	}
	var verrs validator.ValidationErrors
	if errors.As(err, &verrs) {
		// Report the field and the failed rule, never the submitted value.
		first := verrs[0]
		return apperror.ErrInvalidInput.WithMessage(fmt.Sprintf("%s failed %q", first.Field(), first.Tag()))
	}
	return apperror.ErrInternal.WithCause(fmt.Errorf("validate input: %w", err)) // not a rule failure
}
