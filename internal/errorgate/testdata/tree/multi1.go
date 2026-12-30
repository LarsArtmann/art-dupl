package tree

import errorfamily "github.com/larsartmann/go-error-family"

// multi1 uses the shared code a.multi with the Rejection family.
func multi1() error {
	return errorfamily.NewRejection("a.multi", "multi one")
}
