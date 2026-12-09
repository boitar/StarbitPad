package sound

import "time"

const ConnectionDebounce = 120 * time.Millisecond

type ConnectionTracker struct {
	initialized bool
	connected   bool
	candidate   bool
	changedAt   time.Time
}

func (tracker *ConnectionTracker) Update(connected bool, now time.Time) Event {
	if !tracker.initialized {
		tracker.initialized = true
		tracker.candidate = connected
		tracker.changedAt = now
		return ""
	}
	if connected == tracker.connected {
		tracker.candidate = connected
		tracker.changedAt = now
		return ""
	}
	if connected != tracker.candidate {
		tracker.candidate = connected
		tracker.changedAt = now
		return ""
	}
	if now.Sub(tracker.changedAt) < ConnectionDebounce {
		return ""
	}
	tracker.connected = connected
	if connected {
		return Connect
	}
	return Disconnect
}

func MappingChange(wasEnabled, enabled bool) Event {
	if wasEnabled == enabled {
		return ""
	}
	if enabled {
		return MappingOn
	}
	return MappingOff
}
