package sound

import "sync"

type Sink interface {
	Play([]byte)
}

type Player struct {
	mu      sync.RWMutex
	enabled bool
	sink    Sink
	waves   map[Event][]byte
}

func New(enabled bool, sink Sink) *Player {
	if sink == nil {
		sink = systemSink{}
	}
	player := &Player{enabled: enabled, sink: sink, waves: make(map[Event][]byte, len(sequences))}
	for _, event := range Events() {
		if data, err := Generate(event); err == nil {
			player.waves[event] = data
		}
	}
	return player
}

func (player *Player) SetEnabled(enabled bool) {
	player.mu.Lock()
	player.enabled = enabled
	player.mu.Unlock()
}

func (player *Player) Play(event Event) {
	player.mu.RLock()
	defer player.mu.RUnlock()
	if player.enabled {
		if data := player.waves[event]; data != nil {
			player.sink.Play(data)
		}
	}
}
