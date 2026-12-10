package app

import (
	"bytes"
	_ "embed"
	"image"
	"log"
	"sync"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// Where the app's source is, as the AGPL asks of a modified version, and what
// it was made from.
const (
	appSource = "https://github.com/nya-owo/cloudy"
	appOrigin = "https://github.com/egoist/mygo-cloudmusic"
)

//go:embed brand/mascot.png
var mascotPNG []byte

//go:embed brand/icon.png
var brandPNG []byte

func embeddedBitmap(b []byte) func() *ui.Bitmap {
	return sync.OnceValue(func() *ui.Bitmap {
		img, _, err := image.Decode(bytes.NewReader(b))
		if err != nil {
			log.Printf("brand: %v", err)
			return nil
		}
		return ui.NewBitmap(img)
	})
}

// The cat of the app's icon (1.3.12), its face in a circle, and the icon.
var (
	mascot    = embeddedBitmap(mascotPNG)
	brandIcon = embeddedBitmap(brandPNG)
)

// mascotView is who shows where a page has nothing to show.
func mascotView(c *ui.Context, size float32) ui.Element {
	return ui.Image(c, mascot()).Size(size, size).Fit(ui.Cover)
}

// aboutCard says what the app is, whose it is and where its source is.
func (a *app) aboutCard(k *settingsKit) {
	c, ink := k.c, k.ink
	ui.Row(c).Padding(16, 20).Gap(14).AlignItems(ui.Center).Children(func() {
		ui.Image(c, brandIcon()).Size(52, 52).Fit(ui.Cover).Shrink(0)
		ui.Column(c).Grow(1).Shrink(1).MinWidth(0).Gap(3).Children(func() {
			ui.Text(c, mygo.App.Name()+" "+mygo.App.Version()).FontSize(14).FontWeight(700)
			ui.Text(c, "由 nya 制作，基于 egoist/mygo-cloudmusic 修改，以 AGPL-3.0 开源。与网易云音乐官方无关").
				FontSize(12).TextColor(ink.muted).LineHeight(1.4)
		})
		if k.button("source", "源码", iconExternal, false, false).Clicked() {
			openLink(appSource)
		}
		if k.button("origin", "原项目", iconExternal, false, false).Clicked() {
			openLink(appOrigin)
		}
	})
}

// openLink opens a page in the browser, off the frame.
func openLink(url string) {
	go func() {
		if err := mygo.Shell.OpenExternal(url); err != nil {
			log.Printf("open %s: %v", url, err)
		}
	}()
}
