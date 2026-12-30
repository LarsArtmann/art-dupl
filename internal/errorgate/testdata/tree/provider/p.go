package provider

import errorfamily "github.com/larsartmann/go-error-family"

// buildFlow is a BuildFlow provider code excluded from terminal codes by prefix.
func buildFlow() error {
	return errorfamily.NewInfrastructure("provider.x", "provider")
}
