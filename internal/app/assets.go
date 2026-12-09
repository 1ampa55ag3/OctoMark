package app

import (
	"bytes"
	_ "embed"
	"image"
	_ "image/png"
	"sync"

	"github.com/egoist/mygo/ui"
)

//go:embed assets/icon_256.png
var embeddedIconPNG []byte

var (
	iconBitmapOnce sync.Once
	iconBitmap     *ui.Bitmap
)

// AppIconBitmap 返回内嵌的 Go 主题小章鱼图标位图（macOS/Windows/Linux 三端一致）。
func AppIconBitmap() *ui.Bitmap {
	iconBitmapOnce.Do(func() {
		img, _, err := image.Decode(bytes.NewReader(embeddedIconPNG))
		if err == nil && img != nil {
			iconBitmap = ui.NewBitmap(img)
		}
	})
	return iconBitmap
}
