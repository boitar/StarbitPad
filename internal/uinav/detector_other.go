//go:build !windows

package uinav

type nativeDesktop struct{}

func NewDesktop() Desktop { return nativeDesktop{} }

func (nativeDesktop) Window() Window                       { return Window{} }
func (nativeDesktop) Sample(Window, []Point) ([]RGB, bool) { return nil, false }
func (nativeDesktop) OwnsCursor(Window) bool               { return false }

func ApplyIntent(Intent, func(string) error, func(int) error) error { return nil }
