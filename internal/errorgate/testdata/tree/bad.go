package tree

import (
	"errors"
	"fmt"

	duplerrors "github.com/LarsArtmann/art-dupl/errors"
)

// bad carries one forbidden constructor per kind of violation: exactly three
// violations, in this order.
func bad(err error) error {
	first := errors.New("uncoded new")
	second := fmt.Errorf("uncoded errorf %d", 1)
	third := duplerrors.Wrap(err, "ctx")

	_, _, _ = first, second, third

	return nil
}
