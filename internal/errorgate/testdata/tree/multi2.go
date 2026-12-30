package tree

import (
	duplerrors "github.com/LarsArtmann/art-dupl/errors"
	errorfamily "github.com/larsartmann/go-error-family"
)

// multi2 uses the shared code a.multi with the Infrastructure family.
func multi2(err error) error {
	return duplerrors.Annotate(err, errorfamily.Infrastructure, "a.multi", "multi two")
}
