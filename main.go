package main

import (
	"context"
	"log"
	"os"
	"os/signal"

	"github.com/iago-silva-unvoid/tmessage/cache"
	"github.com/iago-silva-unvoid/tmessage/sources"
	"github.com/iago-silva-unvoid/tmessage/ui"
)
 
func main() {
  file, err := os.Create("debug-all.log")
  if err != nil {
    log.Printf("failed to create log file %s, quiting.", file.Name())
    return
  }
  log.SetOutput(file)

  ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
  defer cancel()

  // slack := &sources.Slack{}
  wpp := &sources.Whatsapp{}
  eventsChan := make(chan *sources.Event)
  // slackMessagesCh := slack.GetMessages(ctx)

  // TODO: Should use absolute path
  // TODO: In the future should deal with dir perms
  ctx, mediaCache := cache.NewMediaCache(ctx)

  // eventsChan <- sources.NewEvent(cache.CacheLoadingStartedEventName, nil)
  go func(){
    mediaCache.Load()
    // eventsChan <- sources.NewEvent(cache.CacheLoadingFinishedEventName, nil)
  }()


  wpp.GetMessages(ctx, eventsChan)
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
      log.Printf("eventName: %s, eventData: %+v\n", event.Name, event.Data)
    }
  }
}

