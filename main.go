package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"

	"github.com/iago-silva-unvoid/tmessage/sources"
	"github.com/iago-silva-unvoid/tmessage/ui"
)
 
func main() {
  ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
  // slack := &sources.Slack{}
  wpp := &sources.Whatsapp{}
  eventsChan := make(chan *sources.Event)
  // slackMessagesCh := slack.GetMessages(ctx)
  wpp.GetMessages(ctx, eventsChan)

  defer cancel()


  ui.Run(eventsChan)
  // debug(eventsChan, ctx)
}

func debug(eventsChan chan *sources.Event, ctx context.Context) {
  type Whatever ui.LoginMsg
  for {
    select {
    case <- ctx.Done():
      return
    case event := <- eventsChan:
      fmt.Printf("eventName: %s, eventData: %+v\n", event.Name, event.Data)
    }
  }
}

