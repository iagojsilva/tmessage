package sources

import (
	"context"
	"fmt"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/store/sqlstore"
	"go.mau.fi/whatsmeow/types/events"
	waLog "go.mau.fi/whatsmeow/util/log"
  "database/sql"
   _ "github.com/mattn/go-sqlite3"
)

type Whatsapp struct {}

func eventHandler(messagesCh chan *Message) func(interface{}){
  return func(evt interface{}) {
     var username string
     var text string
     audio := ""
     image := ""
	 switch v := evt.(type) {
	   case *events.Message:
       username = v.Info.PushName
       text = v.Message.GetConversation()
	   }

   message := NewMessage(text, audio, image, NewAuthor(username, "", ""))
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
	//container := sqlstore.NewWithDB(db, "sqlite3", dbLog)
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

	client.AddEventHandler(eventHandler(messagesCh))

	if client.Store.ID == nil {
		// No ID stored, new login
		qrChan, _ := client.GetQRChannel(context.Background())
		err = client.Connect()
		if err != nil {
			panic(err)
		}
		for evt := range qrChan {
			if evt.Event == "code" {
				// Render the QR code here
				// e.g. qrterminal.GenerateHalfBlock(evt.Code, qrterminal.L, os.Stdout)
				// or just manually `echo 2@... | qrencode -t ansiutf8` in a terminal
				fmt.Println("QR code:", evt.Code)
			} else {
				fmt.Println("Login event:", evt.Event)
			}
		}
	} else {
		// Already logged in, just connect
		err = client.Connect()
		if err != nil {
			panic(err)
		}
	}

  go func (){
    for {
    select {
    case <- ctx.Done():
      fmt.Println("[+] Whatsapp: Context is done.")
      client.Disconnect()
    }
  }
}()
  return messagesCh	
}
