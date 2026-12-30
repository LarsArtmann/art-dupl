package pkg

import errorfamily "github.com/larsartmann/go-error-family"

// sdkOnly is an SDK-only code that no CLI run prints.
func sdkOnly() error {
	return errorfamily.NewInfrastructure("sdk.only", "sdk only")
}
