package sources

type Author struct {
  ID string
  Name string
  Email string
  // URL
  ProfilePicturePath string
}
func NewAuthor(id, name, email, picture string) *Author {
  return &Author{
    ID: id,
    Name: name,
    Email: email,
    ProfilePicturePath: picture,
  }
}
// TODO: Doc example of the Event types
type Event struct {
  Name string
  Data any
}

func NewEvent(name string, data any) *Event {
  return &Event{
    Name: name,
    Data: data,
  }
}

type Message struct {
  Text string
  //URL
  Image string
  // URL
  Audio string
  ImageMessageURL string
  VideoMessageURL string
  Author *Author
}

func NewMessage(text, image, video, audio string, author *Author) *Message {
  return &Message{
    Text: text,
    ImageMessageURL: image,
    VideoMessageURL: image,
    Audio: audio,
    Author: author,
  }
}

type Source interface {
  GetMessages() (error, chan Message)
}
