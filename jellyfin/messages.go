package jellyfin

// ReadyMsg is sent when the Jellyfin connection has been established and the
// client is ready to use.
type ReadyMsg struct {
	JF Jellyfin
}
