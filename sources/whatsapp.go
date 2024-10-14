package sources

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/mdp/qrterminal/v3"

	"database/sql"

	_ "github.com/mattn/go-sqlite3"
	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/store/sqlstore"
	"go.mau.fi/whatsmeow/types/events"
	waLog "go.mau.fi/whatsmeow/util/log"
)

type Whatsapp struct {}

func eventHandler(client *whatsmeow.Client, messagesCh chan *Message) func(interface{}){
  return func(evt interface{}) {
     var username string
     var text string
     audio := ""
     picture := ""
	 switch v := evt.(type) {
	   case *events.Message:
       fmt.Printf("Event type message: %+v\n", v)
       // Handle group
       userInfo, err := client.GetProfilePictureInfo(v.Info.Sender, &whatsmeow.GetProfilePictureParams{})
       if err != nil {
           log.Printf("Failed to user info: %v", err)
           return
       }
       picture = userInfo.URL
       if v.Info.MessageSource.IsGroup {
         groupInfo, err := client.GetGroupInfo(v.Info.Chat)
         if err != nil {
           log.Printf("Failed to group info: %v", err)
           return
         }
         username = fmt.Sprintf("%s:%s", groupInfo.Name, v.Info.PushName)
         text = v.Message.GetConversation()
       } else {
         username = v.Info.PushName
         text = v.Message.GetConversation()
       }
     default:
       fmt.Printf("Not a event of type message: %+v\n", v)
       break
	   }
   message := NewMessage(text, audio, picture, NewAuthor(username, "", ""))
   messagesCh <- message
  }
}

func (w *Whatsapp) GetMessages(ctx context.Context) chan *Message {
	// |------------------------------------------------------------------------------------------------------|
	// | NOTE: You must also import the appropriate DB connector, e.g. github.com/mattn/go-sqlite3 for SQLite |
	// |------------------------------------------------------------------------------------------------------|
	dbLog := waLog.Stdout("Database", "ERROR", true)
  _, err := sql.Open("sqlite3", "./sqlite.db")
  if err != nil {
    dbLog.Errorf("[-] failed to open database: %v", err)
  }

  container, err := sqlstore.New("sqlite3", "file:./sqlite.db?_foreign_keys=on", dbLog)

	if err != nil {
		panic(err)
	}

	// If you want multiple sessions, remember their JIDs and use .GetDevice(jid) or .GetAllDevices() instead.
	deviceStore, err := container.GetFirstDevice()
	if err != nil {
		panic(err)
	}

	clientLog := waLog.Stdout("Client", "ERROR", true)
	client := whatsmeow.NewClient(deviceStore, clientLog)
  messagesCh := make(chan *Message)

	client.AddEventHandler(eventHandler(client, messagesCh))


  go func (){
    log.Println("[+] Starting authentication")
	  if client.Store.ID == nil {
      log.Println("[+] No session found!")
      log.Println("[+] Generating a QRCode")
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
	  		    	// Render the QR code
  		      qrterminal.GenerateHalfBlock(evt.Code, qrterminal.L, os.Stdout)
	  		    } else {
	  		    	fmt.Println("Login event:", evt.Event)
	  		    }
            return
        }
      }
	  } else {
	  	// Already logged in, just connect
      log.Println("[+] Session found! Connecting...")
	  	err = client.Connect()
	  	if err != nil {
	  		panic(err)
	  	}
      log.Println("[+] Sucessfully connected!")
	  }
    for {
      select {
      case <- ctx.Done():
        fmt.Println("[+] Whatsapp: Context is done.")
        client.Disconnect()
        return
      }
    }
  }()

  return messagesCh	
}
