package sources

import (
  "context"
  "os"
  "fmt"
  "log"

  "database/sql"

  _ "github.com/mattn/go-sqlite3"
  "go.mau.fi/whatsmeow"
  "go.mau.fi/whatsmeow/store/sqlstore"
  "go.mau.fi/whatsmeow/types/events"
  waLog "go.mau.fi/whatsmeow/util/log"
)

const (
  DATABASE_DIR = "/home/iago/.tmessage/"
  DATABASE_FILENAME = "sqlite.db"
  DATABASE_PATH = DATABASE_DIR + DATABASE_FILENAME

  QRCodeEventName = "qrcode"
  TextMessageEventName = "text-message"
  VideoMessageEventName = "video-message"
  AudioMessageEventName = "audio-message"
  ImageMessageEventName = "image-message"
  StickerMessageEventName = "sticker-message"
  LoginEventName = "login"
  SessionFoundEventName = "session-found"
  LoginSuccessEventName = "login-success"
  ContexDoneEventName = "context-done"
)

type Whatsapp struct {}

type FileLogger struct {}

func (l FileLogger) Warnf(msg string, args ...interface{}) {
  // log.Printf(msg, args)
}
func (l FileLogger) Errorf(msg string, args ...interface{}) {
  log.Printf(msg, args...)
}
func (l FileLogger) Infof(msg string, args ...interface{}) {
  // log.Printf(msg, args)
}
func (l FileLogger) Debugf(msg string, args ...interface{}) {
  // log.Printf(msg, args)
}
func (l FileLogger) Sub(module string) waLog.Logger {
  return l
}

func eventHandler(ctx context.Context, client *whatsmeow.Client, messagesCh chan *Event) func(interface{}){
  return func(evt interface{}) {
    var id string
    var profilePictureID string
    var username string
    var text string
    var profilePicture string
    var media Media
    var eventName string

    switch v := evt.(type) {
    case *events.Message:
      log.Printf("Event type message: %+v\n", v)
      // Handle group
      userInfo, err := client.GetProfilePictureInfo(v.Info.Sender, &whatsmeow.GetProfilePictureParams{})
      if err != nil {
        log.Printf("Failed to user info: %v", err)
        return
      }
      id = v.Info.Sender.User
      profilePictureID = userInfo.ID
      profilePicture = userInfo.URL
      if v.Info.MessageSource.IsGroup {
        groupInfo, err := client.GetGroupInfo(v.Info.Chat)
        if err != nil {
          log.Printf("Failed to group info: %v", err)
          return
        }
        username = fmt.Sprintf("%s: %s", groupInfo.Name, v.Info.PushName)
      } else {
        username = v.Info.PushName
      }
      switch v.Info.Type {
      case "text":
        eventName = TextMessageEventName
        text = v.Message.GetConversation()

      case "media":
        switch v.Info.MediaType {
        case "image":
          image, err := client.Download(v.Message.GetImageMessage())
          if err != nil {
            log.Printf("failed to download image, reason: %v", err)
          }
          eventName = ImageMessageEventName
          media = NewMedia(v.Info.ID, v.Message.GetImageMessage().GetMimetype(), image)
          text = v.Message.ImageMessage.GetCaption()
        case "video":
          video, err := client.Download(v.Message.GetVideoMessage())
          if err != nil {
            log.Printf("failed to download video, reason: %v", err)
          }
          eventName = VideoMessageEventName
          media = NewMedia(v.Info.ID, v.Message.GetVideoMessage().GetMimetype(), video)
          text = v.Message.VideoMessage.GetCaption()
        case "audio", "ptt":
          audio, err := client.Download(v.Message.GetAudioMessage())
          if err != nil {
            log.Printf("failed to download audio, reason: %v", err)
          }
          eventName = AudioMessageEventName
          media = NewMedia(v.Info.ID, v.Message.GetAudioMessage().GetMimetype(), audio)
        case "sticker":
          sticker, err := client.Download(v.Message.GetStickerMessage())
          if err != nil {
            log.Printf("failed to download sticker, reason: %v", err)
          }
          eventName = StickerMessageEventName
          media = NewMedia(v.Info.ID, v.Message.GetStickerMessage().GetMimetype(), sticker)
        default:
          log.Printf("Not a event of type message: %+v\n", v)
          break
        }
      }
      // If .GetConversion is nil then it is a reply
      quotedText := v.Message.GetExtendedTextMessage().GetContextInfo().GetQuotedMessage().GetConversation()
      if quotedText != "" {
        switch eventName {
        case TextMessageEventName:
          message := v.Message.ExtendedTextMessage.GetText()
          text = fmt.Sprintf("> %s\n%s", quotedText, message)
        case ImageMessageEventName, VideoMessageEventName, StickerMessageEventName, AudioMessageEventName:
          text = fmt.Sprintf("> %s\n%s", "[replied a media message]", "[no text]")
          log.Printf("on image message, quotedText is not nil: %s", quotedText)
        }
      }
      author := NewAuthor(ctx, id, username, "", profilePictureID, profilePicture)
      log.Printf("new message event name: %s", eventName)
      message := NewMessage(ctx, eventName, text, media, author)
      messagesCh <- NewEvent(eventName, message)
    }
  }
}

func (w *Whatsapp) GetMessages(ctx context.Context, eventsChan chan *Event) {
  // |------------------------------------------------------------------------------------------------------|
  // | NOTE: You must also import the appropriate DB connector, e.g. github.com/mattn/go-sqlite3 for SQLite |
  // |------------------------------------------------------------------------------------------------------|
  logger := FileLogger{}
  _, err := sql.Open("sqlite3", DATABASE_PATH)
  if err != nil {
    logger.Errorf("[-] failed to open database: %v", err)
  }

  _, err = os.Stat(DATABASE_DIR)
  if os.IsNotExist(err) {
    err = os.Mkdir(DATABASE_DIR, 0777)
    if err != nil {
      logger.Errorf("[-] failed to created database dir: %s, reason: %v", DATABASE_DIR, err)
    }
  }
  container, err := sqlstore.New("sqlite3", fmt.Sprintf("file:%s?_foreign_keys=on", DATABASE_PATH), logger)

  if err != nil {
    panic(err)
  }

  // If you want multiple sessions, remember their JIDs and use .GetDevice(jid) or .GetAllDevices() instead.
  deviceStore, err := container.GetFirstDevice()
  if err != nil {
    panic(err)
  }

  client := whatsmeow.NewClient(deviceStore, logger)

  client.AddEventHandler(eventHandler(ctx, client, eventsChan))


  go func (){
    // log.Println("[+] Starting authentication")
    if client.Store.ID == nil {
      // log.Println("[+] No session found!")
      // log.Println("[+] Generating a QRCode")
      // No ID stored, new login
      qrChan, err := client.GetQRChannel(context.Background())
      if err != nil {
        panic(err)
      }

      err = client.Connect()
      if err != nil {
        panic(err)
      }

      for {
        select {
        case <- ctx.Done():
          fmt.Println("[+] Whatsapp-auth: Context is done.")
          client.Disconnect()
        case evt := <- qrChan:
          if evt.Event == "code" {
            eventsChan <- NewEvent(QRCodeEventName, evt.Code) 
          } else {
            eventsChan <- NewEvent(LoginEventName, evt.Event) 
          }
          return
        }
      }
    } else {
      // Already logged in, just connect
      eventsChan <- NewEvent(SessionFoundEventName, "A session was found, connecting...") 
      err = client.Connect()
      if err != nil {
        panic(err)
      }
      eventsChan <- NewEvent(LoginSuccessEventName,"Sucessfull login") 
    }
    for {
      select {
      case <- ctx.Done():
        fmt.Println("[+] Whatsapp: Context is done.")
        eventsChan <- NewEvent(ContexDoneEventName, "context is done") 
        client.Disconnect()
        return
      }
    }
  }()
}
