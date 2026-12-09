package sound

import (
	"encoding/binary"
	"math"
	"testing"
)

func TestEveryEventBuildsSafeMonoPCM(t *testing.T) {
	for _, event := range Events() {
		t.Run(string(event), func(t *testing.T) {
			data, err := Generate(event)
			if err != nil {
				t.Fatal(err)
			}
			if string(data[:4]) != "RIFF" || string(data[8:12]) != "WAVE" || string(data[12:16]) != "fmt " ||
				binary.LittleEndian.Uint16(data[20:22]) != 1 || binary.LittleEndian.Uint16(data[22:24]) != 1 ||
				binary.LittleEndian.Uint32(data[24:28]) != sampleRate || binary.LittleEndian.Uint16(data[34:36]) != 16 ||
				string(data[36:40]) != "data" || binary.LittleEndian.Uint32(data[4:8]) != uint32(len(data)-8) ||
				binary.LittleEndian.Uint32(data[40:44]) != uint32(len(data)-44) {
				t.Fatalf("invalid PCM RIFF/WAVE header: %x", data[:44])
			}
			peak := uint32(0)
			var nonzero bool
			for offset := 44; offset < len(data); offset += 2 {
				sample := int16(binary.LittleEndian.Uint16(data[offset : offset+2]))
				absolute := uint32(math.Abs(float64(sample)))
				if absolute > peak {
					peak = absolute
				}
				nonzero = nonzero || sample != 0
			}
			if !nonzero || peak > uint32(math.MaxInt16/4) {
				t.Fatalf("unexpected sample peak %d, nonzero %t", peak, nonzero)
			}
		})
	}
	if _, err := Generate("unknown"); err != ErrUnknownEvent {
		t.Fatalf("unknown sound event error = %v", err)
	}
}

type testSink struct{ plays int }

func (sink *testSink) Play(data []byte) {
	if len(data) == 0 {
		panic("empty waveform")
	}
	sink.plays++
}

func TestDisabledPlayerDoesNotReachSystemSink(t *testing.T) {
	sink := &testSink{}
	player := New(false, sink)
	player.Play(Connect)
	if sink.plays != 0 {
		t.Fatal("muted player reached audio sink")
	}
	player.SetEnabled(true)
	player.Play(Connect)
	if sink.plays != 1 {
		t.Fatalf("enabled player sent %d sounds", sink.plays)
	}
	player.SetEnabled(false)
	player.Play(Disconnect)
	if sink.plays != 1 {
		t.Fatal("muted player reached audio sink after the switch was disabled")
	}
}
