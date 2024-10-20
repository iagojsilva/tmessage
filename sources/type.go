package sources

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/iago-silva-unvoid/tmessage/cache"
	"github.com/iago-silva-unvoid/tmessage/http"
)

type Author struct {
  ID string
  Name string
  Email string
  ProfilePicture ProfilePicture
}

type ProfilePicture struct {
  URL string
  ID string
  Path string
}

func NewProfilePicture(id, url, path string) ProfilePicture {
  return ProfilePicture{
    ID: id,
    URL: url,
    Path: fmt.Sprintf(path),
  }
}

func NewAuthor(ctx context.Context, id, name, email, profilePictureID, profilePictureURL string) *Author {
  var profilePicturePath string

  mediaCache, ok := cache.FromContextMediaCache(ctx)
  if !ok {
    log.Println("couldn't get media cache")
  }
  item, err := mediaCache.Get(profilePictureID)

  if err != nil {
    log.Printf("could not download get media from cache, reason: %s", err)

    if err == cache.CacheItemNotFoundErr {
      destinationPath := mediaCache.Join(fmt.Sprintf("%s.%s", profilePictureID, "png"))
      ctx, cancel := context.WithTimeout(ctx, time.Second * 5)
      defer cancel()
      err = http.DownloadPicture(ctx, destinationPath, profilePictureURL)

      if err != nil {
        log.Printf("could not download profile picture, reason: %s", err)
      } else {
        mediaCache.Set(profilePictureID, profilePicturePath)
      }
    }
  } else {
    profilePicturePath = item.Value
  }

  profilePicture := NewProfilePicture(profilePictureID, profilePictureURL, profilePicturePath)

  return &Author{
    ID: id,
    Name: name,
    Email: email,
    ProfilePicture: profilePicture,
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
  AudioMessageURL string
  ImageMessageURL string
  VideoMessageURL string
  Author *Author
}

func NewMessage(ctx context.Context, text, image, video, audio string, author *Author) *Message {
  return &Message{
    Text: text,
    ImageMessageURL: image,
    VideoMessageURL: video,
    AudioMessageURL: audio,
    Author: author,
  }
}

type Source interface {
  GetMessages() (error, chan Message)
}
