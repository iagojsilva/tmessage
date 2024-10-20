package sources

import (
	"context"
	"fmt"
	"log"
	"os"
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

type Message struct {
  Text string
  AudioMessagePath string
  ImageMessageURL string
  VideoMessageURL string
  Author *Author
}

type AudioMessage struct {
  ID string
  Audio []byte
}

func NewAudioMessage(id string, audio []byte) AudioMessage {
  return AudioMessage{
    ID: id,
    Audio: audio,
  }
}

// func GetAudio(ctx context.Context, audioInfo AudioMessage) string {
//   mediaCache, ok := cache.FromContextMediaCache(ctx)
//   // Should never happen
//   if !ok {
//     log.Println("couldn't get media cache")
//   }
//   item, err := mediaCache.Get(audioInfo.ID)
// 
//   if err == cache.CacheItemNotFoundErr {
//     audioFilename := fmt.Sprintf("%s.%s", audioInfo.ID, "mp3")
//     audioPath := mediaCache.Join(audioFilename)
//     ctx, cancel := context.WithTimeout(ctx, time.Second * 5)
//     defer cancel()
//     err = http.DownloadMedia(ctx, audioPath, audioInfo.URL)
// 
//     if err != nil {
//       log.Printf("could not download audio, reason: %s", err)
//     } else {
//       mediaCache.Set(audioInfo.ID, audioPath)
//     }
//     return audioPath
//   } else {
//     return item.Value
//   }
// }
func WriteAudioToFile(ctx context.Context, audioInfo AudioMessage) string {
  mediaCache, ok := cache.FromContextMediaCache(ctx)
  // Should never happen
  if !ok {
    log.Println("couldn't get media cache")
  }
  item, err := mediaCache.Get(audioInfo.ID)

  if err == cache.CacheItemNotFoundErr {
    filepath := mediaCache.Join(audioInfo.ID + ".ogg")
    file, err := os.Create(filepath)
    defer file.Close()
    if err != nil {
      log.Printf("failed to created file, reason %v", err)
    }
    n, err := file.Write(audioInfo.Audio)

    if err != nil {
      log.Printf("failed to write audio to file, reason %v", err)
    }

    if n != len(audioInfo.Audio){
      log.Printf("wrote %d, expected %d", n, len(audioInfo.Audio))
    }
    mediaCache.Set(audioInfo.ID, filepath)
    return filepath
  } else {
    return item.Value
  }

}

func NewMessage(ctx context.Context, text, image, video, eventName string, audio AudioMessage, author *Author) *Message {
  var audioMessagePath string
  switch eventName {
  case AudioMessageEventName:
    audioMessagePath = WriteAudioToFile(ctx, audio)
  }
  

  return &Message{
    Text: text,
    ImageMessageURL: image,
    VideoMessageURL: video,
    AudioMessagePath: audioMessagePath,
    Author: author,
  }
}

type Source interface {
  GetMessages() (error, chan Message)
}
