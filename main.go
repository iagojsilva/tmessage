package main

import (
	"context"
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
}

