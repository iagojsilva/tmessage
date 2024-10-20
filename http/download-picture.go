package http

import (
	"context"
	"io"
	"net/http"
	"os"
)

func DownloadPicture(ctx context.Context, destinationPath, url string) error {
  req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
  if err != nil {
    return err
  }

  file, err := os.Create(destinationPath)
  if err != nil {
    return err
  }
  defer file.Close()


  res, err := http.DefaultClient.Do(req)
  if err != nil {
    return err
  }
  defer res.Body.Close()
  _, err = io.Copy(file, res.Body)
  if err != nil {
    return err
  }
  return nil
} 
