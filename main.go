package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"

	"github.com/iago-silva-unvoid/tmessage/sources"
)
 
func main() {
 
  ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
  slack := &sources.Slack{}
  messagesCh := slack.GetMessages(ctx)

  defer cancel()

  for {
     select {
     case <- ctx.Done():
       fmt.Println("Context is done!")
       return
     case msg := <- messagesCh:
       fmt.Printf("[+] Message received: [%s] %s\n", msg.Author.Name, msg.Text)
     }
  }
}





