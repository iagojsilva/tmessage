package main
 
import (
    "context"
    "log"
    "os"
    "errors"
    "strings"
    "fmt"
 
    "github.com/joho/godotenv"
    "github.com/slack-go/slack"
    "github.com/slack-go/slack/slackevents"
    "github.com/slack-go/slack/socketmode"
)
 
func main() {
 
    godotenv.Load(".env")
 
    token := os.Getenv("SLACK_USER_TOKEN")
    appToken := os.Getenv("SLACK_SOCKET_TOKEN")
 
    client := slack.New(token, slack.OptionDebug(false), slack.OptionAppLevelToken(appToken))
 
    socketClient := socketmode.New(
        client,
        socketmode.OptionDebug(false),
        socketmode.OptionLog(log.New(os.Stdout, "socketmode: ", log.Lshortfile|log.LstdFlags)),
    )
 
    messageEventInternalCH := make(chan *MessageEventInternal)

    ctx, cancel := context.WithCancel(context.Background())
 
    defer cancel()
 
    go func(ctx context.Context, client *slack.Client, socketClient *socketmode.Client) {
        for {
            select {
            case <-ctx.Done():
                log.Println("Shutting down socketmode listener")
                return
            case event := <-socketClient.Events:
 
                switch event.Type {
        
                case socketmode.EventTypeEventsAPI:
 
                    eventsAPI, ok := event.Data.(slackevents.EventsAPIEvent)
                    if !ok {
                        log.Printf("Could not type cast the event to the EventsAPI: %v\n", event)
                        continue
                    }
 
                    socketClient.Ack(*event.Request)
                    err := HandleEventMessage(eventsAPI, client, messageEventInternalCH)
                    if err != nil {
                      log.Fatal(err)
                    }
                }
            }
        }
    }(ctx, client, socketClient)
 
    go socketClient.Run()

    for {
      select {
      case <- ctx.Done():
        fmt.Println("Context is done!")
        return
      case msg := <- messageEventInternalCH:
        fmt.Printf("[+] Message received: [%s:%s] %s\n", msg.ChannelName, msg.Username, msg.Message)
      }
    }
}


func HandleEventMessage(event slackevents.EventsAPIEvent, client *slack.Client, msgCH chan *MessageEventInternal) error {
    switch event.Type {
 
    case slackevents.CallbackEvent:
        innerEvent := event.InnerEvent
        switch evnt := innerEvent.Data.(type) {
        case *slackevents.MessageEvent:
          err := HandleAppMentionEventToBot(evnt, client, msgCH)
            if err != nil {
                return err
            }
        default:
          return errors.New("unsupported event type")
        }
    }
    return nil
}

func HandleAppMentionEventToBot(event *slackevents.MessageEvent, client *slack.Client, messageEventInternalCH chan *MessageEventInternal) error {
    user, err := client.GetUserInfo(event.User)
    if err != nil {
        return err
    }
    channel, err := client.GetConversationInfo(&slack.GetConversationInfoInput{ChannelID: event.Channel, IncludeLocale: false, IncludeNumMembers: false})
    if err != nil {
      fmt.Println("Error getting channel info... Killing")
      log.Fatal(err)
    }
    var channelName string
    if channel.Name != "" {
        channelName = channel.Name
    } else {
      userDest, err := client.GetUserInfo(channel.User)
      if err != nil {
        fmt.Println("Error getting user info... Killing")
        log.Fatal(err)
      }
      channelName = userDest.RealName
    }
    message := strings.ToLower(event.Text)
    username := user.RealName
    messageEventInternal := New(channelName, username, message)
    messageEventInternalCH <- messageEventInternal 

    return nil
}

type MessageEventInternal struct {
  ChannelName string
  Username string
  Message string
}


func New(channelName, username, message string) *MessageEventInternal {
  return &MessageEventInternal{
    ChannelName: channelName,
    Username: username,
    Message: message,
  }
}

