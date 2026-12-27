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
	"github.com/donkahlero/galdr/model"
)

type wizardErr struct {
	error
}

func (wizardErr) Is(target error) bool {
	return target == errWizard
}

type configSavedMsg struct {
	msg string
}

var (
	focusedStyle        = lipgloss.NewStyle().Foreground(lipgloss.Color("201"))
	blurredStyle        = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
	noStyle             = lipgloss.NewStyle()
	helpStyle           = lipgloss.NewStyle().Foreground(lipgloss.Color("86"))
	errorStyle          = lipgloss.NewStyle().Foreground(lipgloss.Color("196"))
	cursorModeHelpStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("244"))
	inputBoxStyle       = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(lipgloss.Color("201")).
				Padding(1, 2)

	focusedButton = focusedStyle.Render("[ Submit ]")
	blurredButton = fmt.Sprintf("[ %s ]", blurredStyle.Render("Submit"))

	errWizard = errors.New("configuration wizard error")
)

const inputWidth = 40

type configWizard struct {
	focusIndex int
	inputs     []textinput.Model
	quitting   bool
	err        string
	width      int
	height     int
}

func ConfigWizard() configWizard {
	ret := configWizard{
		inputs: make([]textinput.Model, 3),
	}

	for i := range ret.inputs {
		t := textinput.New()
		s := t.Styles()

		s.Cursor.Color = lipgloss.Color("205")
		s.Focused.Prompt = focusedStyle
		s.Focused.Text = focusedStyle
		s.Blurred.Prompt = blurredStyle
		s.Blurred.Text = blurredStyle
		t.SetStyles(s)
		t.SetWidth(inputWidth)

		switch i {
		case 0:
			t.Placeholder = "Jellyfin Instance URL"
			t.SetValue(viper.GetString(config.KeyJellyfinURL))
			t.Focus()
		case 1:
			t.Placeholder = "Jellyfin Username"
			t.SetValue(viper.GetString(config.KeyJellyfinUser))
		case 2:
			t.Placeholder = "Jellyfin User Password"
			t.SetValue(viper.GetString(config.KeyJellyfinPass))
			t.EchoMode = textinput.EchoPassword
			t.EchoCharacter = '*'
		}

		ret.inputs[i] = t
	}

	return ret
}

func (m configWizard) Init() tea.Cmd {
	return textinput.Blink
}

func (m configWizard) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
	case model.ErrMsg:
		m.err = msg.Err.Error()
		return m, nil
	case tea.KeyPressMsg:
		switch msg.String() {
		case "ctrl+c", "esc":
			m.quitting = true
			return m, tea.Quit
		case "tab", "shift+tab", "enter", "up", "down":
			s := msg.String()

			if s == "enter" && m.focusIndex == len(m.inputs) {
				return m, m.submit()
			}

			if s == "up" || s == "shift+tab" {
				m.focusIndex--
			} else {
				m.focusIndex++
			}

			if m.focusIndex > len(m.inputs) {
				m.focusIndex = 0
			} else if m.focusIndex < 0 {
				m.focusIndex = len(m.inputs)
			}

			cmds := make([]tea.Cmd, len(m.inputs))
			for i := 0; i <= len(m.inputs)-1; i++ {
				if i == m.focusIndex {
					cmds[i] = m.inputs[i].Focus()
					continue
				}
				m.inputs[i].Blur()
			}

			return m, tea.Batch(cmds...)
		}
	}

	cmd := m.updateInputs(msg)

	return m, cmd
}

func (m configWizard) submit() tea.Cmd {
	url := m.inputs[0].Value()
	user := m.inputs[1].Value()
	pass := m.inputs[2].Value()

	return func() tea.Msg {
		if url == "" || user == "" || pass == "" {
			return model.ErrMsg{
				Err: wizardErr{errors.New("all fields are required")},
			}
		}

		if err := config.SaveJellyfin(url, user, pass); err != nil {
			return model.ErrMsg{
				Err: wizardErr{err},
			}
		}

		return configSavedMsg{
			msg: "done",
		}
	}
}

func (m *configWizard) updateInputs(msg tea.Msg) tea.Cmd {
	cmds := make([]tea.Cmd, len(m.inputs))

	for i := range m.inputs {
		m.inputs[i], cmds[i] = m.inputs[i].Update(msg)
	}

	return tea.Batch(cmds...)
}

func (s configWizard) View() tea.View {
	var inputs strings.Builder

	for i, in := range s.inputs {
		inputs.WriteString(in.View())
		if i < len(s.inputs)-1 {
			inputs.WriteRune('\n')
		}
	}

	button := blurredButton
	if s.focusIndex == len(s.inputs) {
		button = focusedButton
	}

	content := lipgloss.JoinVertical(
		lipgloss.Center,
		helpStyle.Render("galdr configuration missing."),
		helpStyle.Render("please add required data."),
		"",
		inputBoxStyle.Render(inputs.String()),
		"",
		button,
	)

	if s.err != "" {
		content = lipgloss.JoinVertical(lipgloss.Center, content, "", errorStyle.Render(s.err))
	}

	if s.quitting {
		content += "\n"
	}

	v := tea.NewView(
		lipgloss.Place(
			s.width,
			s.height,
			lipgloss.Center,
			lipgloss.Center,
			content,
		),
	)

	return v
}
