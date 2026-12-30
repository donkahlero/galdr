package player

type Status int

const (
	StatusUnknown Status = iota
	StatusStopped
	StatusPlaying
	StatusPaused
)

func (s Status) String() string {
	switch s {
	case StatusStopped:
		return "stopped"
	case StatusPlaying:
		return "playing"
	case StatusPaused:
		return "paused"
	default:
		return "unknown"
	}
}

func (s Status) Icon() string {
	switch s {
	case StatusStopped:
		return "■"
	case StatusPlaying:
		return "▶"
	case StatusPaused:
		return "⏸"
	default:
		return "?"
	}
}
