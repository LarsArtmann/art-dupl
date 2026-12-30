package tree

import "errors"

// badTest builds an uncoded error in a test file the scan must skip.
func badTest() error {
	return errors.New("test uncoded")
}
