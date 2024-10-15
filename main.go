package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"

	"github.com/iago-silva-unvoid/tmessage/sources"
	"github.com/iago-silva-unvoid/tmessage/ui"
)
 
func mainx() {
 
  ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
  slack := &sources.Slack{}
  wpp := &sources.Whatsapp{}
  slackMessagesCh := slack.GetMessages(ctx)
  wppMessagesCh := wpp.GetMessages(ctx)

  defer cancel()

  for {
     select {
     case <- ctx.Done():
       fmt.Println("[+] main.go: Context is done!")
       return
     case msg := <- slackMessagesCh:
       fmt.Printf("[+] slack: %s - %s\n", msg.Author.Name, msg.Text)
     case msg := <- wppMessagesCh:
       fmt.Printf("[+] wpp: %s - %s\n", msg.Author.Name, msg.Text)
     }
  }
}


func main(){
  ui.List()
}


