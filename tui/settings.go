package tui

import (
	"errors"
	"fmt"
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/spf13/viper"

	"github.com/donkahlero/galdr/config"
)

var (
	selectedSettingStyle   = lipgloss.NewStyle().Foreground(selectedSettingColor)
	unselectedSettingStyle = lipgloss.NewStyle().Foreground(unselectedSettingColor)
)

const (
	saveButton   = " SUBMIT "
	cancelButton = " CANCEL "
)

type settings struct {
	width  int
	height int

	focusedIndex int
	styles       []lipgloss.Style

	jellyfinActive     bool
	jellyfinTextInputs []textinput.Model
}

const (
	inputWidth = 40

	jellyfinActiveIdx        = 0
	jellyfinSettingsStartIdx = 1
	saveIdx                  = 4
	cancelIdx                = 5
	lastSettingsIdx          = cancelIdx
)

func newSettings() settings {
	ret := settings{
		styles:             make([]lipgloss.Style, lastSettingsIdx+1),
		jellyfinActive:     viper.GetBool(config.KeyJellyfinActive),
		jellyfinTextInputs: make([]textinput.Model, 3),
	}

	for i := range ret.jellyfinTextInputs {
		t := textinput.New()
		s := t.Styles()

		s.Cursor.Color = highlightColor
		s.Focused.Prompt = selectedSettingStyle
		s.Focused.Text = selectedSettingStyle
		s.Blurred.Prompt = unselectedSettingStyle
		s.Blurred.Text = unselectedSettingStyle

		t.SetWidth(inputWidth)

		switch i {
		case 0:
			t.Prompt = "Jellyfin URL: "
			t.Placeholder = "http(s)://jellyfin.example.com"
			t.SetValue(viper.GetString(config.KeyJellyfinURL))
		case 1:
			t.Prompt = "Jellyfin Username: "
			t.Placeholder = "erniebert"
			t.SetValue(viper.GetString(config.KeyJellyfinUser))
		case 2:
			t.Prompt = "Jellyfin Password: "
			t.Placeholder = "topsecret"
			t.SetValue(viper.GetString(config.KeyJellyfinPass))
			t.EchoMode = textinput.EchoPassword
			t.EchoCharacter = '*'
		}

		ret.jellyfinTextInputs[i] = t
	}

	return ret
}

func (s settings) Init() tea.Cmd {
	return nil
}

func (s settings) CapturesInput() bool {
	return s.focusedIndex >= jellyfinSettingsStartIdx &&
		s.focusedIndex < jellyfinSettingsStartIdx+len(s.jellyfinTextInputs)
}

func (s settings) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		s.width = msg.Width
		s.height = msg.Height
	case tea.KeyPressMsg:
		switch msg.String() {
		case "tab", "shift+tab", "enter", "up", "down":
			msgStr := msg.String()

			if msgStr == "enter" && s.focusedIndex == saveIdx {
				return s, s.save()
			} else if msgStr == "enter" && s.focusedIndex == cancelIdx {
				return s, s.cancel()
			} else if msgStr == "enter" && s.focusedIndex == jellyfinActiveIdx {
				s.jellyfinActive = !s.jellyfinActive
				return s, nil
			}

			if msgStr == "up" || msgStr == "shift+tab" {
				s.focusedIndex--
				if !s.jellyfinActive && s.focusedIndex == len(s.jellyfinTextInputs) {
					s.focusedIndex = jellyfinActiveIdx
				}
			} else {
				s.focusedIndex++
				if !s.jellyfinActive && s.focusedIndex == jellyfinSettingsStartIdx {
					s.focusedIndex = saveIdx
				}
			}

			if s.focusedIndex > lastSettingsIdx {
				s.focusedIndex = 0
			} else if s.focusedIndex < 0 {
				s.focusedIndex = lastSettingsIdx
			}

			cmds := make([]tea.Cmd, len(s.jellyfinTextInputs))
			for i := range s.jellyfinTextInputs {
				if i+jellyfinSettingsStartIdx == s.focusedIndex {
					cmds[i] = s.jellyfinTextInputs[i].Focus()
					continue
				}
				s.jellyfinTextInputs[i].Blur()
			}

			return s, tea.Batch(cmds...)
		}
	}

	cmds := make([]tea.Cmd, len(s.jellyfinTextInputs))

	for i := range s.jellyfinTextInputs {
		s.jellyfinTextInputs[i], cmds[i] = s.jellyfinTextInputs[i].Update(msg)
	}

	return s, tea.Batch(cmds...)
}

func (s settings) save() tea.Cmd {
	url := s.jellyfinTextInputs[0].Value()
	user := s.jellyfinTextInputs[1].Value()
	pass := s.jellyfinTextInputs[2].Value()

	return func() tea.Msg {
		if url == "" || user == "" || pass == "" {
			return errMsg{
				err: errors.New("all jellyfin-specific fields are required"),
			}
		}

		if err := config.SaveJellyfin(url, user, pass); err != nil {
			return errMsg{
				err: fmt.Errorf("failed to save jellyfin configuration: %w", err),
			}
		}

		return infoMsg{
			info: "settings saved successfully",
		}
	}
}

func (s settings) cancel() tea.Cmd {
	return func() tea.Msg {
		return cancelMsg{}
	}
}

func (s settings) View() tea.View {
	for i := range s.styles {
		if i == s.focusedIndex {
			s.styles[i] = selectedSettingStyle
		} else {
			s.styles[i] = unselectedSettingStyle
		}
	}

	var inputs strings.Builder
	var buttons strings.Builder

	inputs.WriteString(lipgloss.NewStyle().Underline(true).Render("galdr Settings"))
	inputs.WriteString("\n\n")

	if s.jellyfinActive {
		if s.focusedIndex == jellyfinActiveIdx {
			inputs.WriteRune('[')
			inputs.WriteString(s.styles[jellyfinActiveIdx].Bold(true).Render("x"))
			inputs.WriteRune(']')
			inputs.WriteString(s.styles[jellyfinActiveIdx].Render(" Jellyfin"))
		} else {
			inputs.WriteString("[ ]")
			inputs.WriteString(s.styles[jellyfinActiveIdx].Render(" Jellyfin"))
		}

		inputs.WriteString("\n\n")

		for i, in := range s.jellyfinTextInputs {
			inputs.WriteString(in.View())
			if i < len(s.jellyfinTextInputs)-1 {
				inputs.WriteRune('\n')
			}
		}
	} else {
		inputs.WriteString(s.styles[jellyfinActiveIdx].Render("[ ]"))
		inputs.WriteString(s.styles[jellyfinActiveIdx].Render(" Jellyfin"))
	}

	if s.focusedIndex == saveIdx {
		buttons.WriteRune('[')
		buttons.WriteString(s.styles[saveIdx].Bold(true).Render(saveButton))
		buttons.WriteRune(']')
	} else {
		buttons.WriteString(s.styles[saveIdx].Render("[" + saveButton + "]"))
	}

	buttons.WriteString("  ")

	if s.focusedIndex == cancelIdx {
		buttons.WriteRune('[')
		buttons.WriteString(s.styles[cancelIdx].Bold(true).Render(cancelButton))
		buttons.WriteRune(']')
	} else {
		buttons.WriteString(s.styles[cancelIdx].Render("[" + cancelButton + "]"))
	}

	content := lipgloss.JoinVertical(
		lipgloss.Top,
		lipgloss.Place(s.width, s.height-1, lipgloss.Left, lipgloss.Top, inputs.String()),
		lipgloss.Place(s.width, 1, lipgloss.Right, lipgloss.Bottom, buttons.String()),
	)

	return tea.NewView(
		lipgloss.Place(
			s.width,
			s.height,
			lipgloss.Center,
			lipgloss.Center,
			content,
		),
	)
}
