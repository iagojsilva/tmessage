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
