package tree

import (
	"errors"
	"fmt"
	"io"

	duplerrors "github.com/LarsArtmann/art-dupl/errors"
	errorfamily "github.com/larsartmann/go-error-family"
)

// ok uses only coded constructors, plus stdlib errors and fmt calls the
// invariant allows: zero violations, two codes.
func ok(err error) error {
	_ = errorfamily.NewRejection("a.ok", "msg")

	_ = duplerrors.Annotate(err, errorfamily.Infrastructure, "a.ok2", "msg")

	_ = errors.Is(err, io.EOF)
	_ = fmt.Sprintf("%d", 1)

	return nil
}
