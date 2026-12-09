//go:build !windows

package uinav

import (
	"errors"
	"io"
)

func probe(io.Writer) error { return errors.New("GDI probe requires Windows") }
