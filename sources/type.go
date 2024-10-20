package sources

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"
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
    log.Printf("could not get media from cache, reason: %s", err)

    if err == cache.CacheItemNotFoundErr {
      profilePicturePath = fmt.Sprintf("%s.%s", profilePictureID, "png")
      destinationPath := mediaCache.Join(profilePicturePath)
      ctx, cancel := context.WithTimeout(ctx, time.Second * 5)
      defer cancel()
      err = http.DownloadMedia(ctx, destinationPath, profilePictureURL)

      if err != nil {
        log.Printf("could not download profile picture, reason: %s", err)
      } else {
        mediaCache.Set(profilePictureID, destinationPath)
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



func NewMedia(id, mimeType string, content []byte) Media {
  return Media{
    ID: id,
    MimeType: mimeType,
    Content: content,
  }
}

type Media struct {
  ID string
  Content []byte
  MimeType string
}

func WriteMediaToFile(ctx context.Context, media Media) string {
    mediaCache, ok := cache.FromContextMediaCache(ctx)
    // Should never happen
    if !ok {
      log.Println("couldn't get media cache")
    }
    item, err := mediaCache.Get(media.ID)

    if err == cache.CacheItemNotFoundErr {
      filetype := strings.Split(media.MimeType, "/")[1]
      filepath := mediaCache.Join(media.ID + "." + filetype)
      file, err := os.Create(filepath)
      defer file.Close()
      if err != nil {
        log.Printf("failed to created file, reason %v", err)
      }
      n, err := file.Write(media.Content)

      if err != nil {
        log.Printf("failed to write content to file, reason %v", err)
      }

      if n != len(media.Content){
        log.Printf("wrote %d, expected %d", n, len(media.Content))
      }
      mediaCache.Set(media.ID, filepath)
      return filepath
    } else {
      return item.Value
    }
}

type Message struct {
  Text string
  Type string
  ContentPath string
  Author *Author
}
func NewMessage(ctx context.Context, eventName, text string, media Media, author *Author) *Message {
  var contentPath string
  switch eventName {
    case StickerMessageEventName, ImageMessageEventName, VideoMessageEventName, AudioMessageEventName:
      contentPath = WriteMediaToFile(ctx, media)
  }

  return &Message{
    Text: text,
    ContentPath: contentPath,
    Author: author,
  }
}

type Source interface {
  GetMessages() (error, chan Message)
}
