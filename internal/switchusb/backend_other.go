//go:build !windows

package switchusb

import "context"

func New() *Backend {
	_, cancel := context.WithCancel(context.Background())
	backend := newBackend(cancel)
	backend.err = "Switch 2 USB fallback is only available on Windows"
	close(backend.done)
	return backend
}
