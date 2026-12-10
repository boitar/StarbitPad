//go:build !windows

package input

import "errors"

var errUnsupported = errors.New("native input is only available on Windows")

type unavailableSink struct{}

func (unavailableSink) SendAction(string, bool) error { return errUnsupported }
func (unavailableSink) MoveMouse(int, int) error      { return errUnsupported }
func (unavailableSink) SendWheel(int) error           { return errUnsupported }

var nativeDispatcher = NewDispatcher(unavailableSink{})

func BeginPeriod() error             { return nil }
func EndPeriod()                     {}
func DefaultDispatcher() *Dispatcher { return nativeDispatcher }
func Apply(frame Frame) error        { return nativeDispatcher.Apply(frame) }
func SendAction(action string, down bool) error {
	return Apply(Frame{Actions: []ActionEvent{{Action: action, Down: down}}})
}
func SendKey(name string, down bool) error         { return SendAction(name, down) }
func SendMouseButton(name string, down bool) error { return SendAction(name, down) }
func MoveMouse(dx, dy int) error                   { return Apply(Frame{MouseX: dx, MouseY: dy}) }
func SendWheel(delta int) error                    { return Apply(Frame{Wheels: []int{delta}}) }
func Retry() error                                 { return nativeDispatcher.Retry() }
func Flush() error                                 { return nativeDispatcher.Flush() }
func FlushWithRetries(retries int) error           { return nativeDispatcher.FlushWithRetries(retries) }
func HeldActions() []string                        { return nativeDispatcher.Held() }
func SyntheticMouseDown() bool                     { return nativeDispatcher.SyntheticMouseDown() }
func InputFailureCount() uint64                    { return 0 }
func IsDown(int) bool                              { return false }
func CursorVisible() bool                          { return false }
func ForegroundIsOwnProcess() bool                 { return false }
func ForegroundIsGame() bool                       { return false }
func IsAdmin() bool                                { return false }
func Elevate([]string) (bool, error)               { return false, errUnsupported }
