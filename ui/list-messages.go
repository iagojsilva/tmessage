package ui

import (
	"bytes"
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/iago-silva-unvoid/tmessage/sources"
	"github.com/mdp/qrterminal/v3"
)

type model struct {
   eventsChan chan *sources.Event
   events []*sources.Event
}

func initialModel(eventsChan chan *sources.Event) model {
	return model{
    eventsChan: eventsChan,
	}
}

func waitForActivity(events chan *sources.Event) tea.Cmd {
  return func() tea.Msg {
     return <-events
  }
}

func (m model) Init() tea.Cmd {
  return tea.Batch(
    waitForActivity(m.eventsChan),
  )
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
  switch value := msg.(type) {
  case tea.KeyMsg:
    return m, tea.Quit
  case *sources.Event:
    m.events = append(m.events, value)
    return m, waitForActivity(m.eventsChan)
  default:
   return m, nil
  }
}

func (m model) View() string {
    // The header
    s := "Whatsapp\n\n"
    for _, event := range m.events {
          switch event.Name {
          case "qrcode":
            qrcode, ok := event.Data.(string) 
            if !ok {
              s += "\nQRCode is not a string"
            }
            var buf bytes.Buffer
            qrterminal.GenerateHalfBlock(qrcode, qrterminal.L, &buf) 
            s += buf.String()
          case "message":
            message, ok := event.Data.(*sources.Message)
            if !ok {
              s += "\nEvent type 'message' is not a *sources.Message"
            }
            s += fmt.Sprintf("%s\n%s\n\n", message.Author.Name, message.Text)
          }
    }
    // The footer
    s += "\nPress q to quit.\n"

    // Send the UI for rendering
    return s
}

func Run(eventsChan chan *sources.Event) {
    p := tea.NewProgram(initialModel(eventsChan))
    if _, err := p.Run(); err != nil {
        fmt.Printf("Alas, there's been an error: %v", err)
        os.Exit(1)
    }
}
