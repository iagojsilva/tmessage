package ui

import (
  "bytes"
  "fmt"
  "log"
  "os"

  "github.com/charmbracelet/bubbles/key"
  "github.com/charmbracelet/bubbles/list"
  tea "github.com/charmbracelet/bubbletea"
  "github.com/charmbracelet/lipgloss"
  "github.com/iago-silva-unvoid/tmessage/sources"
  "github.com/iago-silva-unvoid/tmessage/ui/media"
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
  sender, text, profilePicturePath, contentPath, eventName string
}

func newItem(eventName string, message *sources.Message) item {
  var authorName string
  var text string 

  switch eventName {
  case sources.TextMessageEventName:
    authorName = message.Author.Name
    text = message.Text
  case sources.StickerMessageEventName:
    authorName = message.Author.Name + " - 🔖"
    text = message.Text
  case sources.ImageMessageEventName:
    authorName = message.Author.Name + " - 📷"
    text = message.Text
  case sources.VideoMessageEventName:
    authorName = message.Author.Name + " - 🎥"
    text = message.Text
  case sources.AudioMessageEventName:
    authorName = message.Author.Name + " - 🎧"
    text = message.Text
  }
  if text == "" {
    text = "[no text]"
  }
  return item{
    eventName: eventName,
    sender: authorName,
    text: text,
    profilePicturePath: message.Author.ProfilePicture.Path,
    contentPath: message.ContentPath,
  }
}

func (i item) Title() string       { return i.sender }
func (i item) Description() string { return i.text }
func (i item) FilterValue() string { return i.sender }

type model struct {
  eventsChan chan *sources.Event
  list list.Model
  qrcode string
}

func initialModel(eventsChan chan *sources.Event) model {
  itemStyle := list.NewDefaultItemStyles()
  itemStyle.NormalDesc = itemStyle.NormalDesc.Height(2)
  itemStyle.SelectedTitle = lipgloss.NewStyle().
  Border(lipgloss.NormalBorder(), false, false, false, true).
  BorderForeground(wppColor).
  Foreground(wppColor).
  Padding(0, 0, 0, 1)

  itemStyle.SelectedDesc = itemStyle.SelectedTitle.
  Foreground(wppColor).
  Height(2)


  delegate := list.NewDefaultDelegate()
  delegate.Styles = itemStyle
  delegate.SetHeight(3)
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
type StickerMessageMsg *sources.Message
type VideoMessageMsg *sources.Message
type AudioMessageMsg *sources.Message
type LoginMsg string
type SessionFoundMsg string
type LoginSuccessMsg string
type ContextDoneMsg  string

func waitForEvent(events chan *sources.Event) tea.Cmd {
  return func() tea.Msg {
    event := <- events
    switch event.Name{
    case sources.QRCodeEventName:
      return QRCodeMsg(event.Data.(string))
    case sources.TextMessageEventName:
      return TextMessageMsg(event.Data.(*sources.Message))
    case sources.StickerMessageEventName:
      return StickerMessageMsg(event.Data.(*sources.Message))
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
      log.Println("Default nil")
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
      media.ShowImage(item.profilePicturePath)
    }
    if msg.String() == "p" {
      rawItem := m.list.SelectedItem()
      item, ok := rawItem.(item)
      if !ok {
        log.Printf("item is not a item: %+v", item)
      }
      switch item.eventName {
      case sources.ImageMessageEventName, sources.StickerMessageEventName:
        media.ShowImage(item.contentPath)
      case sources.VideoMessageEventName:
        media.PlayVideo(item.contentPath)
      case sources.AudioMessageEventName:
        media.PlayAudio(item.contentPath)
      }
      return m, nil 
    }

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
    media.PlayMessageNotification()
    cmd := m.list.InsertItem(len(m.list.Items()), newItem(sources.TextMessageEventName, msg))
    return m, tea.Batch(cmd, waitForEvent(m.eventsChan))
  case ImageMessageMsg:
    m.qrcode = ""
    media.PlayMessageNotification()
    cmd := m.list.InsertItem(len(m.list.Items()), newItem(sources.ImageMessageEventName, msg))
    return m, tea.Batch(cmd, waitForEvent(m.eventsChan))
  case StickerMessageMsg:
    m.qrcode = ""
    media.PlayMessageNotification()
    cmd := m.list.InsertItem(len(m.list.Items()), newItem(sources.StickerMessageEventName, msg))
    return m, tea.Batch(cmd, waitForEvent(m.eventsChan))
  case VideoMessageMsg:
    m.qrcode = ""
    media.PlayMessageNotification()
    cmd := m.list.InsertItem(len(m.list.Items()), newItem(sources.VideoMessageEventName, msg))
    return m, tea.Batch(cmd, waitForEvent(m.eventsChan))
  case AudioMessageMsg:
    m.qrcode = ""
    media.PlayMessageNotification()
    cmd := m.list.InsertItem(len(m.list.Items()), newItem(sources.AudioMessageEventName, msg))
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

