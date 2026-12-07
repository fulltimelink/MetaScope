package app

import (
	"container/list"
	"image"
	"image/draw"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"os"
	"sync"

	"github.com/egoist/mygo/ui"
	_ "github.com/gen2brain/heic"
	_ "golang.org/x/image/bmp"
	xdraw "golang.org/x/image/draw"
	_ "golang.org/x/image/tiff"
	_ "golang.org/x/image/webp"
)

type thumbEntry struct {
	key string
	bmp *ui.Bitmap
}

// ThumbnailCache is a thread-safe LRU cache for decoded UI bitmaps.
type ThumbnailCache struct {
	mu       sync.Mutex
	capacity int
	ll       *list.List
	items    map[string]*list.Element
}

// NewThumbnailCache creates a new LRU cache with the given max item capacity.
func NewThumbnailCache(capacity int) *ThumbnailCache {
	if capacity <= 0 {
		capacity = 48
	}
	return &ThumbnailCache{
		capacity: capacity,
		ll:       list.New(),
		items:    make(map[string]*list.Element, capacity),
	}
}

// Get retrieves a cached *ui.Bitmap by file path.
func (c *ThumbnailCache) Get(path string) *ui.Bitmap {
	c.mu.Lock()
	defer c.mu.Unlock()
	if el, ok := c.items[path]; ok {
		c.ll.MoveToFront(el)
		return el.Value.(*thumbEntry).bmp
	}
	return nil
}

// Put inserts a *ui.Bitmap into the LRU cache.
func (c *ThumbnailCache) Put(path string, bmp *ui.Bitmap) {
	if bmp == nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if el, ok := c.items[path]; ok {
		c.ll.MoveToFront(el)
		el.Value.(*thumbEntry).bmp = bmp
		return
	}
	el := c.ll.PushFront(&thumbEntry{key: path, bmp: bmp})
	c.items[path] = el
	if c.ll.Len() > c.capacity {
		oldest := c.ll.Back()
		if oldest != nil {
			c.ll.Remove(oldest)
			delete(c.items, oldest.Value.(*thumbEntry).key)
		}
	}
}

// DecodeThumbnail decodes an image file, scales it to fit maxSide, and applies EXIF orientation.
func DecodeThumbnail(path string, maxSide, orientation int) (*ui.Bitmap, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	src, _, err := image.Decode(f)
	if err != nil {
		return nil, err
	}

	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	if w <= 0 || h <= 0 {
		return nil, nil
	}

	// Scale down preserving aspect ratio
	dstW, dstH := w, h
	if w > maxSide || h > maxSide {
		if w >= h {
			dstW = maxSide
			dstH = max(1, h*maxSide/w)
		} else {
			dstH = maxSide
			dstW = max(1, w*maxSide/h)
		}
	}

	scaled := image.NewRGBA(image.Rect(0, 0, dstW, dstH))
	xdraw.CatmullRom.Scale(scaled, scaled.Bounds(), src, b, draw.Over, nil)

	oriented := applyOrientation(scaled, orientation)
	return ui.NewBitmap(oriented), nil
}

func applyOrientation(src *image.RGBA, orientation int) *image.RGBA {
	w := src.Bounds().Dx()
	h := src.Bounds().Dy()
	switch orientation {
	case 3: // Rotate 180
		dst := image.NewRGBA(image.Rect(0, 0, w, h))
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				dst.SetRGBA(w-1-x, h-1-y, src.RGBAAt(x, y))
			}
		}
		return dst
	case 6: // Rotate 90 CW
		dst := image.NewRGBA(image.Rect(0, 0, h, w))
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				dst.SetRGBA(h-1-y, x, src.RGBAAt(x, y))
			}
		}
		return dst
	case 8: // Rotate 270 CW (90 CCW)
		dst := image.NewRGBA(image.Rect(0, 0, h, w))
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				dst.SetRGBA(y, w-1-x, src.RGBAAt(x, y))
			}
		}
		return dst
	default:
		return src
	}
}
