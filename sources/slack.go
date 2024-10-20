// package sources
// import (
//     "context"
//     "log"
//     "os"
//     "errors"
//     "strings"
//     "fmt"
//  
//     "github.com/joho/godotenv"
//     "github.com/slack-go/slack"
//     "github.com/slack-go/slack/slackevents"
//     "github.com/slack-go/slack/socketmode"
// )
// type Slack struct {
// }
// 
// func getClients() (*slack.Client, *socketmode.Client){
//     godotenv.Load(".env")
//  
//     token := os.Getenv("SLACK_USER_TOKEN")
//     appToken := os.Getenv("SLACK_SOCKET_TOKEN")
//  
//     client := slack.New(token, slack.OptionDebug(false), slack.OptionAppLevelToken(appToken))
//  
//     socketClient := socketmode.New(
//         client,
//         socketmode.OptionDebug(false),
//         socketmode.OptionLog(log.New(os.Stdout, "socketmode: ", log.Lshortfile|log.LstdFlags)),
//     )
//      return client, socketClient
// }
// 
// func (s *Slack) GetMessages(ctx context.Context) (chan *Message) {
//     client, socketClient := getClients() 
//     messagesCh := make(chan *Message)
// 
//     go func(ctx context.Context, client *slack.Client, socketClient *socketmode.Client) {
//            for {
//             select {
//             case <-ctx.Done():
//               log.Println("[+] slack: Context is done!")
//               return
//             case event := <-socketClient.Events:
//                 switch event.Type {
//                 case socketmode.EventTypeEventsAPI:
//                     eventsAPI, ok := event.Data.(slackevents.EventsAPIEvent)
//                     if !ok {
//                         log.Printf("Could not type cast the event to the EventsAPI: %v\n", event)
//                         continue
//                     }
//                     socketClient.Ack(*event.Request)
//                     err := HandleEventMessage(eventsAPI, client, messagesCh)
//                     if err != nil {
//                       log.Fatal(err)
//                     }
//                 }
//             }
//         }
//     }(ctx, client, socketClient)
//  
//     go socketClient.Run()
//     return messagesCh
// }
// 
// func HandleEventMessage(event slackevents.EventsAPIEvent, client *slack.Client, messagesCh chan *Message) error {
//     switch event.Type {
//  
//     case slackevents.CallbackEvent:
//         innerEvent := event.InnerEvent
//         switch evnt := innerEvent.Data.(type) {
//         case *slackevents.MessageEvent:
//           err := HandleMessageEvent(evnt, client, messagesCh)
//             if err != nil {
//                 return err
//             }
//         default:
//           return errors.New("unsupported event type")
//         }
//     }
//     return nil
// }
// 
// func HandleMessageEvent(event *slackevents.MessageEvent, client *slack.Client, messagesCh chan *Message) error {
//     user, err := client.GetUserInfo(event.User)
//     if err != nil {
//         return err
//     }
//     channel, err := client.GetConversationInfo(&slack.GetConversationInfoInput{ChannelID: event.Channel, IncludeLocale: false, IncludeNumMembers: false})
//     if err != nil {
//       fmt.Println("Error getting channel info... Killing")
//       log.Fatal(err)
//     }
//     var channelName string
//     if channel.Name != "" {
//         channelName = channel.Name
//     } else {
//       userDest, err := client.GetUserInfo(channel.User)
//       if err != nil {
//         fmt.Println("Error getting user info... Killing")
//         log.Fatal(err)
//       }
//       channelName = userDest.RealName
//     }
//     text := strings.ToLower(event.Text)
//     author := NewAuthor(context.Background(), "", fmt.Sprintf("%s:%s", user.RealName, channelName), "", "", "")
//     message := NewMessage(context.Background(),text, "", "", "", NewAudioMessage("", ""), author)
//     messagesCh <- message 
// 
//     return nil
// }
package sources
