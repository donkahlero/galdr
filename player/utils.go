package player

import (
	"fmt"
	"io"

	"github.com/gopxl/beep/v2"
	"github.com/gopxl/beep/v2/flac"
	"github.com/gopxl/beep/v2/mp3"
	"github.com/gopxl/beep/v2/wav"
)

func decode(rc io.ReadCloser, mediaType string) (beep.StreamSeekCloser, beep.Format, error) {
	switch mediaType {
	case "audio/flac", "audio/x-flac":
		return flac.Decode(rc)
	case "audio/mpeg", "audio/mp3":
		return mp3.Decode(rc)
	case "audio/wav", "audio/x-wav", "audio/wave":
		return wav.Decode(rc)
	}

	return nil, beep.Format{}, fmt.Errorf("unsupported media type %q", mediaType)
}
