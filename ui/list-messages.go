package ui

import (
	"bytes"
	"fmt"
	"log"
	"os"
	"os/exec"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/iago-silva-unvoid/tmessage/sources"
	"github.com/iago-silva-unvoid/tmessage/ui/audio"
	"github.com/mdp/qrterminal/v3"
)

var (
  titleStyle = lipgloss.NewStyle().
    Foreground(lipgloss.Color("#FFFDF5")).
    Background(lipgloss.Color("#25A065")).
    Padding(0, 1)
  wppColor = lipgloss.Color("#25A065")
  docStyle = lipgloss.NewStyle().Margin(2,2)
)

type item struct {
  sender, text, picture, audio string
}

func newItem(sender, text, picture, audio string) item {
  return item{
    sender: sender,
    text: text,
    picture: picture,
    audio: audio,
  }
}

func (i item) Title() string       { return i.sender }
func (i item) Description() string { return i.text }
func (i item) FilterValue() string { return i.sender }

type model struct {
  eventsChan chan *sources.Event
  list list.Model
  qrcode string
  profilePicture string
}

func initialModel(eventsChan chan *sources.Event) model {
  itemStyle := list.NewDefaultItemStyles()
	itemStyle.SelectedTitle = lipgloss.NewStyle().
		Border(lipgloss.NormalBorder(), false, false, false, true).
		BorderForeground(wppColor).
		Foreground(wppColor).
		Padding(0, 0, 0, 1)

	itemStyle.SelectedDesc = itemStyle.SelectedTitle.
		Foreground(wppColor)

  delegate := list.NewDefaultDelegate()
  delegate.Styles = itemStyle
  delegate.ShortHelpFunc = func() []key.Binding {
    i :=
    key.NewBinding(
      key.WithKeys("i"),
      key.WithHelp("i", "open profile picture"),
    )
    return []key.Binding{i}
  }
  list := list.New([]list.Item{}, delegate, 0, 0)
  list.Title = "Whatsapp"
  list.Styles.Title = titleStyle

  return model{
    eventsChan: eventsChan,
    list: list,
  }
}

// Msg

type QRCodeMsg string
type TextMessageMsg *sources.Message
type ImageMessageMsg *sources.Message
type VideoMessageMsg *sources.Message
type AudioMessageMsg *sources.Message
type LoginMsg string
type SessionFoundMsg string
type LoginSuccessMsg string
type ContextDoneMsg  string
type ProfilePictureBack  string

func waitForEvent(events chan *sources.Event) tea.Cmd {
  return func() tea.Msg {
    event := <- events
    switch event.Name{
    case sources.QRCodeEventName:
      return QRCodeMsg(event.Data.(string))
    case sources.TextMessageEventName:
      return TextMessageMsg(event.Data.(*sources.Message))
    case sources.ImageMessageEventName:
      return ImageMessageMsg(event.Data.(*sources.Message))
    case sources.AudioMessageEventName:
      return AudioMessageMsg(event.Data.(*sources.Message))
    case sources.VideoMessageEventName:
      return VideoMessageMsg(event.Data.(*sources.Message))
    case sources.LoginEventName:
      return LoginMsg(event.Data.(string))
    case sources.SessionFoundEventName:
      return SessionFoundMsg(event.Data.(string))
    case sources.LoginSuccessEventName:
      return LoginSuccessMsg(event.Data.(string))
    case sources.ContexDoneEventName:
      return ContextDoneMsg(event.Data.(string))
    default:
      // log.Println("Default nil")
      return nil
    }
  }
}

func (m model) Init() tea.Cmd {
  return waitForEvent(m.eventsChan)
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
  log.Printf("%+v\n", msg)
  switch msg := msg.(type) {
  case tea.KeyMsg:
    if msg.String() == "q" {
      return m, tea.Quit
    }
    if msg.String() == "i" {
      rawItem := m.list.SelectedItem()
      item, ok := rawItem.(item)
      if !ok {
        log.Printf("item is not a item: %+v", item)
      }
      cmd := func() tea.Msg {
        return ProfilePictureBack("")
      }
      m.profilePicture = item.picture
      return m, cmd 
    }
    if msg.String() == "p" {
      rawItem := m.list.SelectedItem()
      item, ok := rawItem.(item)
      if !ok {
        log.Printf("item is not a item: %+v", item)
      }
      audio.Play(item.audio)
      return m, nil 
    }
  case ProfilePictureBack:
    m.profilePicture = ""

  case tea.WindowSizeMsg:
    h, v := docStyle.GetFrameSize()
    m.list.SetSize(msg.Width-h, msg.Height-v)
  case QRCodeMsg:
    qrcode := string(msg)
    var buf bytes.Buffer
    qrterminal.GenerateHalfBlock(qrcode, qrterminal.L, &buf)
    m.qrcode = buf.String()
    return m, waitForEvent(m.eventsChan)
    // TODO: Does not fire after QRCode, should be another event
  case LoginSuccessMsg:
    m.qrcode = ""
    return m, waitForEvent(m.eventsChan)
  case TextMessageMsg:
    m.qrcode = ""
    // TODO: Code smell, shouldn't be needed
    //if msg.Text == ""{
    //  return m, waitForEvent(m.eventsChan)
    //}
    audio.PlayMessageNotification()
    cmd := m.list.InsertItem(len(m.list.Items()), newItem(msg.Author.Name, msg.Text, msg.Author.ProfilePicture.URL, ""))
    return m, tea.Batch(cmd, waitForEvent(m.eventsChan))
  case ImageMessageMsg:
    m.qrcode = ""
    // TODO: Code smell, shouldn't be needed
    //if msg.Text == ""{
    //  return m, waitForEvent(m.eventsChan)
    //}
    audio.PlayMessageNotification()
    cmd := m.list.InsertItem(len(m.list.Items()), newItem(msg.Author.Name + " - 📷", msg.Text, msg.Author.ProfilePicture.Path, ""))
    return m, tea.Batch(cmd, waitForEvent(m.eventsChan))
  case VideoMessageMsg:
    m.qrcode = ""
    audio.PlayMessageNotification()
    cmd := m.list.InsertItem(len(m.list.Items()), newItem(msg.Author.Name + " - 🎥", msg.Text, msg.Author.ProfilePicture.Path, ""))
    return m, tea.Batch(cmd, waitForEvent(m.eventsChan))
  case AudioMessageMsg:
    m.qrcode = ""
    audio.PlayMessageNotification()
    cmd := m.list.InsertItem(len(m.list.Items()), newItem(msg.Author.Name + " - 🎧", "[this is a audio message, hit p to play]", msg.Author.ProfilePicture.Path, msg.AudioMessagePath))
    return m, tea.Batch(cmd, waitForEvent(m.eventsChan))
  }
  var cmd tea.Cmd
  m.list, cmd = m.list.Update(msg)
  return m, tea.Batch(cmd, waitForEvent(m.eventsChan))
}

func (m model) View() string {
  if m.qrcode != "" {
    return m.qrcode
  }
  if m.profilePicture != "" {
    cmd := exec.Command("feh", "-F", m.profilePicture)
    cmd.Start()

    // This is needed only for me Iago
    cmd = exec.Command("xdotool", "key", "ctrl+space")
    cmd.Start()
  }
  return docStyle.Render(m.list.View())
}

func Run(eventsChan chan *sources.Event) {
  m := initialModel(eventsChan)
  
  p := tea.NewProgram(m, tea.WithAltScreen()) 
  if _, err := p.Run(); err != nil {
    fmt.Printf("Alas, there's been an error: %v", err)
    os.Exit(1)
  }
}

