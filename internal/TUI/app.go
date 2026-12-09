package tui

import (
	"context"
	"strings"

	"linetty/internal/client"

	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type screen int

const (
	welcomeScreen screen = iota
	chatScreen
)

type Model struct {
	width            int
	height           int
	selected         int
	activeRoom       string
	rooms            []string
	input            textinput.Model
	usernameInput    textinput.Model
	username         string
	messages         map[string][]string
	viewport         viewport.Model
	client           *client.Client
	status           string
	connectedRoom    string
	screen           screen
	welcomeRoomIndex int
}

type connectedMsg struct {
	client *client.Client
}
type connectionErrorMsg struct {
	err error
}
type recieveMsgs struct {
	message string
	err     error
}

var (
	welcomePanelStyle = lipgloss.NewStyle().
				
				Border(lipgloss.RoundedBorder()).
				BorderForeground(lipgloss.Color("#3A3A3A")).
				Padding(2, 4).
				Align(lipgloss.Center)

	inputContainerStyle = lipgloss.NewStyle().
				Width(36).
				Border(lipgloss.RoundedBorder()).
				BorderForeground(lipgloss.Color("#555")).
				Padding(0, 1)

	separator = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#444444")).
			Render("────────────────────")

	appStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#D4D4D4")).
			Background(lipgloss.Color("#151515"))

	sidebarStyle = lipgloss.NewStyle().
			Width(24).
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#454545")).
			Padding(1)

	chatStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#454545")).
			Padding(1)

	activeRoomStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FFFFFF")).
			Background(lipgloss.Color("#343434")).
			Bold(true).
			Padding(0, 1)
	roomStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#999999")).
			Padding(0, 1)

	selectedRoomStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#FFFFFF")).
				Background(lipgloss.Color("#454545")).
				Bold(true).
				Padding(0, 1)
	titleStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#fff")).
			Bold(true)
	welcomeLabelStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#999999")).
				Bold(true)
)

func connectCmd(username, room string) tea.Cmd {
	return func() tea.Msg {
		c, err := client.Connect(
			context.Background(),
			username,
			room,
		)
		if err != nil {
			return connectionErrorMsg{err: err}
		}

		return connectedMsg{client: c}
	}
}

func readMsgCmd(c *client.Client) tea.Cmd {
	return func() tea.Msg {
		message, err := c.Read()

		return recieveMsgs{
			message: message,
			err:     err,
		}
	}
}
func sendMsgCmd(c *client.Client, message string) tea.Cmd {
	return func() tea.Msg {
		err := c.Send(message)

		if err != nil {
			return connectionErrorMsg{err: err}
		}

		return nil
	}
}

func InitialModel() Model {
	input := textinput.New()
	input.Placeholder = "Type a message..."
	input.Focus()
	input.CharLimit = 3000
	input.Width = 40
	vp := viewport.New(40, 10)
	vp.SetContent("No messages yet...")

	usernameInput := textinput.New()
	usernameInput.Focus()
	usernameInput.Placeholder = "Enter username."
	usernameInput.CharLimit = 24
	usernameInput.Width = 30

	return Model{
		rooms:         []string{"general", "random", "development"},
		activeRoom:    "general",
		input:         input,
		viewport:      vp,
		messages:      make(map[string][]string),
		screen:        welcomeScreen,
		usernameInput: usernameInput,
	}
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

		sidebarWidth := 20

		chatWidth := m.width - sidebarWidth - 4
		chatHeight := m.height - 10

		if chatWidth < 20 {
			chatWidth = 20
		}
		if chatHeight < 5 {
			chatHeight = 5
		}

		m.viewport.Width = chatWidth
		m.viewport.Height = chatHeight
		m.input.Width = chatWidth - 4

	case connectedMsg:
		m.screen = chatScreen
		m.client = msg.client
		m.connectedRoom = m.activeRoom
		m.status = "Connected"

		return m, readMsgCmd(m.client)

	case recieveMsgs:
		if msg.err != nil {
			m.status = "Disconnected: " + msg.err.Error()
			return m, nil
		}

		room := m.connectedRoom

		m.messages[room] = append(
			m.messages[room],
			msg.message,
		)

		if m.activeRoom == room {
			m.viewport.SetContent(
				strings.Join(m.messages[room], "\n"),
			)
			m.viewport.GotoBottom()
		}

		return m, readMsgCmd(m.client)

	case connectionErrorMsg:
		m.status = "Connection failed: " + msg.err.Error()

	case tea.KeyMsg:
		if m.screen == welcomeScreen {
			switch msg.String() {
			case "left":
				if m.welcomeRoomIndex > 0 {
					m.welcomeRoomIndex--
				}
			case "right":
				if m.welcomeRoomIndex < len(m.rooms)-1 {
					m.welcomeRoomIndex++
				}
			case "enter":
				username := strings.TrimSpace(m.usernameInput.Value())
				if username == "" {
					m.status = "Username cannot be empty"
					return m, nil
				}
				if len(username) > 24 {
					m.status = "Username cannot be longer than 24"
					return m, nil
				}
				if strings.ContainsAny(username, " !@#$%^&*()+={}[]:;\"'<>,.?/\\|`~") {
					m.status = "Username contains invalid characters!"
					return m, nil
				}
				m.username = username

				m.activeRoom = m.rooms[m.welcomeRoomIndex]

				m.status = "connecting..."

				return m, connectCmd(m.username, m.activeRoom)

			default:
				var cmd tea.Cmd
				m.usernameInput, cmd = m.usernameInput.Update(msg)
				return m, cmd
			}

			return m, nil
		}
		switch msg.String() {
		case "ctrl+c":
			return m, tea.Quit

		case "up":
			if m.selected > 0 {
				m.selected--
			}

		case "down":
			if m.selected < len(m.rooms)-1 {
				m.selected++
			}

		case "enter":

			message := strings.TrimSpace(m.input.Value())

			if message != "" {
				m.input.Reset()
				if m.client != nil {
					return m, sendMsgCmd(m.client, message)
				}
				m.input.Reset()
			} else if len(m.rooms) > 0 {
				newRoom := m.rooms[m.selected]

				if newRoom == m.activeRoom {
					break
				}

				if m.client != nil {
					m.client.Close()
					m.client = nil
				}

				m.activeRoom = newRoom
				m.connectedRoom = ""

				roomMessages := m.messages[m.activeRoom]

				if len(roomMessages) == 0 {
					m.viewport.SetContent("No messages yet.")
				} else {
					m.viewport.SetContent(strings.Join(roomMessages, "\n"))
				}

				m.viewport.GotoBottom()

				m.status = "Connecting..."
				return m, connectCmd(m.username, m.activeRoom)
			}
		case "pgup":
			m.viewport, _ = m.viewport.Update(msg)

		case "pgdown":
			m.viewport, _ = m.viewport.Update(msg)

		default:
			var cmd tea.Cmd
			m.input, cmd = m.input.Update(msg)
			return m, cmd
		}
	}

	return m, nil
}

func (m Model) View() string {

	if m.screen == welcomeScreen {
		return m.welcomeView()
	}

	if m.width == 0 {
		return "Loading Linetty..."
	}

	var roomList strings.Builder
	roomList.WriteString("LINETTY\n\nROOMS\n")

	for i, room := range m.rooms {
		roomName := "# " + room

		switch {
		case i == m.selected && room == m.activeRoom:

			roomList.WriteString(
				activeRoomStyle.Render("▸ "+roomName) + "\n",
			)

		case i == m.selected:

			roomList.WriteString(
				selectedRoomStyle.Render("▸ "+roomName) + "\n",
			)

		case room == m.activeRoom:

			roomList.WriteString(
				activeRoomStyle.Render("  "+roomName) + "\n",
			)

		default:
			roomList.WriteString(
				roomStyle.Render("  "+roomName) + "\n",
			)
		}
	}

	roomList.WriteString("\nDIRECT MESSAGES\n  No conversations")

	sidebar := sidebarStyle.Render(roomList.String())

	chatContent := "#" + " " + m.activeRoom +
		"\n\n" + m.viewport.View() +
		"\n\n────────────────────────────\n" +
		"> " + m.input.View()

	chat := chatStyle.
		Width(max(20, m.width-32)).
		Height(max(5, m.height-6)).
		Render(chatContent)

	content := lipgloss.JoinHorizontal(
		lipgloss.Top,
		sidebar,
		chat,
	)

	footer := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#777777")).
		Render("  Type a message    Enter Send    Ctrl+C Quit")

	return appStyle.Render(
		strings.Join([]string{content, footer}, "\n"),
	)
}

func (m Model) welcomeView() string {
	title := titleStyle.Render("LINETTY")
	usernameLabel := welcomeLabelStyle.Render("USERNAME")
	usernameField := inputContainerStyle.Render(m.usernameInput.View())
	roomLabel := welcomeLabelStyle.Render("INITIAL ROOM")
	selectedRoom := m.rooms[m.welcomeRoomIndex]
	roomField := lipgloss.NewStyle().Foreground(lipgloss.Color("#fff")).Render("< " + selectedRoom + " >")

	

	footer := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#777777")).
		Render(" TYPE YOUR USERNAME     ← → SELECT ROOM     ENTER TO JOIN")

	status := ""
	if m.status != "" {
		status = welcomeLabelStyle.Render(m.status)
	}

	content := lipgloss.JoinVertical(
		lipgloss.Center,
		title,
		separator,
		"",
		usernameLabel,
		usernameField,
		"",
		roomLabel,
		roomField,
		"",
		status,
		"\n",
		footer,
	)
	panel := welcomePanelStyle.Render(content)

	return lipgloss.Place(
		m.width,
		m.height,
		lipgloss.Center,
		lipgloss.Center,
		panel,
	)
}

func Run() error {
	p := tea.NewProgram(InitialModel(), tea.WithAltScreen())
	_, err := p.Run()
	return err
}
