<p align="center">
  <img src="assets/galdr.png" alt="galdr" width="60%">
</p>

# galdr

A terminal music player for your [Jellyfin](https://jellyfin.org) library, built with [Bubble Tea](https://github.com/charmbracelet/bubbletea).

> **Work in progress.** Expect rough edges and breaking changes.

## Features

- Browse your library by artist and album
- Stream and play tracks with a queue
- Album artwork in the terminal (Kitty, Sixel, iTerm2 or half-block fallback)
- Playback reporting to Jellyfin (now playing, progress and scrobbling)
- In-app settings

## Getting started

Requires Go 1.27 or newer.

```sh
go run github.com/donkahlero/galdr@latest
```

On first start, open the settings tab with `0` and enter your Jellyfin URL, username and password. The configuration is stored in `~/.galdr/config.yaml`.

## Keys

| Key       | Action                |
|-----------|-----------------------|
| `1`–`9`   | Switch tabs           |
| `0`       | Open settings         |
| `tab`     | Switch artists / tracks |
| `enter`   | Play track            |
| `space`   | Play / pause          |
| `/`       | Filter list           |
| `ctrl+c`  | Quit                  |

## Credits

galdr stands on the shoulders of these great projects:

- [Bubble Tea](https://github.com/charmbracelet/bubbletea), [Bubbles](https://github.com/charmbracelet/bubbles) and [Lip Gloss](https://github.com/charmbracelet/lipgloss) by [Charm](https://charm.land): TUI framework, components and styling
- [Beep](https://github.com/gopxl/beep): audio decoding and playback
- [Viper](https://github.com/spf13/viper): configuration
- [oapi-codegen](https://github.com/oapi-codegen/oapi-codegen): Jellyfin API client generation
- [Jellyfin](https://jellyfin.org): the media server galdr talks to

## License

galdr is licensed under the [GNU General Public License v3.0](LICENSE).
