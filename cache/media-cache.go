package cache

import "context"

const (
  cacheName = "media"
  cachePath = "/home/iago/programming/tmessage/.cache/media"
  MediaCacheContextKey = "media-cache"
)

// NewContext returns a new Context that carries value u.
func NewContextMediaCache(ctx context.Context, mediaCache *Cache[string]) context.Context {
  return context.WithValue(ctx, MediaCacheContextKey, mediaCache)
}

	// FromContext returns the User value stored in ctx, if any.
func FromContextMediaCache(ctx context.Context) (*Cache[string], bool) {
  u, ok := ctx.Value(MediaCacheContextKey).(*Cache[string])
  return u, ok
}

func NewMediaCache(ctx context.Context) (context.Context, *Cache[string]) {
  mediaCache := NewCache(cacheName, cachePath)
  if ctx != nil {
    return NewContextMediaCache(ctx, mediaCache), mediaCache
  }
  return nil, mediaCache
}
  
