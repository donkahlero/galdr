package tui

// inputCapturer is an interface that models can implement to indicate that
// they capture input and should not be updated by the Base model when a key
// is pressed.
type inputCapturer interface {
	CapturesInput() bool
}
