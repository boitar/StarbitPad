//go:build !windows

package sound

type systemSink struct{}

func (systemSink) Play([]byte) {}
