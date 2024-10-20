package cache

import (
	"errors"
	"log"
	"os"
	"path/filepath"
	"strings"
)

const (
  CacheLoadingStartedEventName = "cache-loading-started"
  CacheLoadingFinishedEventName = "cache-loading-finished"
)

var (
  CacheItemNotFoundErr = errors.New("could not find item in the cache")
)

type CacheItem[T string] struct {
  Value T
}

func NewCacheItem[T string](value T) *CacheItem[T] {
  return &CacheItem[T]{
    Value: value,
  }
}

type Cache[T string] struct {
  name string
  cachePath string
  cache map[string]*CacheItem[T]
}

func NewCache[T string](name, cachePath string) *Cache[T]{
  cache := make(map[string]*CacheItem[T])
  return &Cache[T]{
    name: name,
    cache: cache,
    cachePath: cachePath,
  }
}

func (c *Cache[T]) Get(id string) (*CacheItem[T], error) {
  item, ok := c.cache[id]
  if ok {
    log.Printf("%s for %s found in memory", c.name, id)
    return item, nil
  }
  log.Printf("%s for %s not found in memory", c.name, id)
  return nil, CacheItemNotFoundErr
}


func (c *Cache[T]) Set(id string, value T) {
  c.cache[id] = NewCacheItem(value)
  log.Printf("[cache:%s] added %s to the cache: %s", c.name, id, value)
}

func (c *Cache[T]) Join(filename string) string {
  return filepath.Join(c.cachePath, filename)
}

func (c *Cache[T]) Load () {
  files, err := os.ReadDir(c.cachePath) 
  if err != nil {
    if os.IsNotExist(err) {
      err = os.MkdirAll(c.cachePath, 0755)
      if err != nil {
        log.Printf("[cache:%s] failed to create dir %s, reason: %s", c.name, c.cachePath, err)
      }
    } else {
      log.Printf("[cache:%s] failed to read dir %s, reason: %s", c.name, c.cachePath, err)
    }
  }

  for _, file := range files {
    filename := strings.TrimSuffix(file.Name(), filepath.Ext(file.Name()))
    filepath := T(c.Join(file.Name()))
    cacheItem := NewCacheItem(filepath)
    c.cache[filename] = cacheItem
  }
  log.Printf("cache: %+v", c.cache)
}


