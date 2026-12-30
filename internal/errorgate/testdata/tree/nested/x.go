package nested

import "errors"

// bad is an uncoded error of a nested module the scan must skip.
func bad() error {
	return errors.New("nested uncoded")
}
