package sources

type Author struct {
  Name string
  Email string
  // URL
  ProfilePicture string
}
func NewAuthor(name, email, picture string) *Author {
  return &Author{
    Name: name,
    Email: email,
    ProfilePicture: picture,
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
  Author *Author
}

func NewMessage(text, image, audio string, author *Author) *Message {
  return &Message{
    Text: text,
    Image: image,
    Audio: audio,
    Author: author,
  }
}

type Source interface {
  GetMessages() (error, chan Message)
}
