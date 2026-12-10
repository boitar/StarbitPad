//go:build !windows

package hud

func SmallIconSize() int { return 32 }
func LargeIconSize() int { return 32 }

func SetWindowIconFromICO(uintptr, []byte) (func(), error) {
	return func() {}, nil
}
