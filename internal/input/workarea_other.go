//go:build !windows

package input

type WorkArea struct{ Left, Top, Right, Bottom int32 }

func ReadWorkArea(*WorkArea) error { return nil }
