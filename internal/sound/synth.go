package sound

import (
	"encoding/binary"
	"errors"
	"math"
	"time"
)

type Event string

const (
	Connect       Event = "connect"
	Disconnect    Event = "disconnect"
	MappingOn     Event = "mapping_on"
	MappingOff    Event = "mapping_off"
	CalibrateOK   Event = "calibrate_ok"
	QuickMenuOpen Event = "quick_menu_open"
)

const sampleRate = 22050

var ErrUnknownEvent = errors.New("unknown sound event")

type note struct {
	frequency float64
	wave      wave
}

type wave uint8

const (
	square wave = iota
	triangle
	layered
)

var sequences = map[Event][]note{
	Connect:       {{523.25, layered}, {659.25, layered}, {783.99, layered}, {1046.50, layered}},
	Disconnect:    {{392.00, triangle}, {261.63, triangle}},
	MappingOn:     {{523.25, square}, {783.99, square}},
	MappingOff:    {{392.00, triangle}, {293.66, triangle}},
	CalibrateOK:   {{783.99, layered}, {987.77, layered}, {1174.66, layered}},
	QuickMenuOpen: {{587.33, triangle}, {880.00, triangle}},
}

func Events() []Event {
	return []Event{Connect, Disconnect, MappingOn, MappingOff, CalibrateOK, QuickMenuOpen}
}

func Generate(event Event) ([]byte, error) {
	sequence, ok := sequences[event]
	if !ok {
		return nil, ErrUnknownEvent
	}
	const noteDuration = 100 * time.Millisecond
	const pauseDuration = 14 * time.Millisecond
	const attackDuration = 8 * time.Millisecond
	const releaseDuration = 24 * time.Millisecond
	noteSamples := sampleRate * int(noteDuration) / int(time.Second)
	pauseSamples := sampleRate * int(pauseDuration) / int(time.Second)
	count := len(sequence)*noteSamples + (len(sequence)-1)*pauseSamples
	pcm := make([]byte, count*2)
	for index, item := range sequence {
		start := index * (noteSamples + pauseSamples)
		for offset := range noteSamples {
			seconds := float64(offset) / sampleRate
			envelope := 1.0
			if attack := float64(offset) / (sampleRate * attackDuration.Seconds()); attack < 1 {
				envelope = .5 - .5*math.Cos(math.Pi*attack)
			}
			if release := float64(noteSamples-offset) / (sampleRate * releaseDuration.Seconds()); release < 1 {
				envelope *= .5 - .5*math.Cos(math.Pi*release)
			}
			phase := 2 * math.Pi * item.frequency * seconds
			value := oscillator(item.wave, phase) * .2 * envelope
			sample := int16(math.Round(value * math.MaxInt16))
			binary.LittleEndian.PutUint16(pcm[(start+offset)*2:], uint16(sample))
		}
	}
	wav := make([]byte, 44+len(pcm))
	copy(wav, "RIFF")
	binary.LittleEndian.PutUint32(wav[4:8], uint32(len(wav)-8))
	copy(wav[8:16], "WAVEfmt ")
	binary.LittleEndian.PutUint32(wav[16:20], 16)
	binary.LittleEndian.PutUint16(wav[20:22], 1)
	binary.LittleEndian.PutUint16(wav[22:24], 1)
	binary.LittleEndian.PutUint32(wav[24:28], sampleRate)
	binary.LittleEndian.PutUint32(wav[28:32], sampleRate*2)
	binary.LittleEndian.PutUint16(wav[32:34], 2)
	binary.LittleEndian.PutUint16(wav[34:36], 16)
	copy(wav[36:40], "data")
	binary.LittleEndian.PutUint32(wav[40:44], uint32(len(pcm)))
	copy(wav[44:], pcm)
	return wav, nil
}

func oscillator(shape wave, phase float64) float64 {
	sine := math.Sin(phase)
	switch shape {
	case square:
		if sine >= 0 {
			return 1
		}
		return -1
	case triangle:
		return 2 * math.Asin(sine) / math.Pi
	default:
		low := math.Sin(phase / 2)
		return .64*math.Copysign(1, sine) + .36*(2*math.Asin(low)/math.Pi)
	}
}
