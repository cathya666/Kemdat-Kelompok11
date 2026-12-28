// Package todo holds the marker error used by every unfinished stub. PROVIDED.
package todo

import "errors"

var ErrNotImplemented = errors.New("not implemented yet: finish this TODO")
