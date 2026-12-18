package auth

import (
	"context"
	"errors"

	serviceauth "github.com/dockloud/service-auth/core"
)

var ErrValidationFailed = errors.New("validation failed")

func IdentifyCallerService(ctx context.Context, expected []ServicePrincipal) error {
	actual, ok := serviceauth.PrincipalFromContext(ctx)
	for _, principal := range expected {
		if !ok || PrincipalToDomain(actual) != principal {
			return ErrValidationFailed
		}
	}
	return nil
}
