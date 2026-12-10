//go:build !windows

package hud

type BadgeOverlay struct{}

func NewBadgeOverlay() *BadgeOverlay { return &BadgeOverlay{} }
func (*BadgeOverlay) Update([]BadgeItem) {}
func (*BadgeOverlay) Hide()              {}
func (*BadgeOverlay) Close()             {}
