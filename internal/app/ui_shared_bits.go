// The pieces the pages still draw that used to live with the comments and
// the private messages: a listener's picture, the counts' badges, the
// headings of a page's sections, and how long ago a time was.

package app

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"strconv"
	"time"

	"github.com/egoist/mygo/ui"

	"netease-music-mygo/internal/netease"
)

// avatar shows a listener's picture, round, over empty while it loads.
func (a *app) avatar(c *ui.Context, url string, size float32, empty ui.Color) {
	bmp := bitmap(a.art.get(netease.Sized(url, int(size*3)), false))
	box := ui.Box(c).Size(size, size).Radius(size / 2).Shrink(0)
	in := artIn(box, bmp)
	if in < 1 {
		box.Background(empty)
	}
	box.Children(func() { artImage(c, bmp, size/2, in) })
}

// countBadge is how many a capsule counts, as a small capsule of the accent:
// the caller places it.
func countBadge(c *ui.Context, n int, bg, ink ui.Color) ui.Element {
	box := ui.Box(c).MinWidth(15).Height(15).PaddingX(4).Shrink(0).Radius(999).Background(bg).Center().PassThrough()
	box.Children(func() {
		ui.Text(c, countText(n)).FontSize(10.5).FontWeight(600).LineHeight(1).TextAlign(ui.Center).
			TextColor(ink).SingleLine().Translate(0, -0.5)
	})
	return box
}

// countBadgeWidth is about how wide countBadge of n is, with its margin, for
// a row that makes room for it; none, 0.
func countBadgeWidth(n int) float32 {
	if n <= 0 {
		return 0
	}
	return 6 + max(15, 8+6.5*float32(len(countText(n))))
}

func countText(n int) string {
	if n >= 100 {
		return "99+"
	}
	return strconv.Itoa(n)
}

// pageHeading titles a section of a page.
func pageHeading(c *ui.Context, title string) {
	ui.Text(c, title).FontSize(13).FontWeight(700).TextColor(white.Alpha(0.55)).LetterSpacing(0.2).Padding(18, 12, 6, 12)
}

// ago says when a time was, as NetEase does: in minutes or hours while
// recent, then by the day.
func ago(t, now time.Time) string {
	d := now.Sub(t)
	y1, m1, d1 := t.Date()
	y2, m2, d2 := now.Date()
	switch {
	case d < time.Minute:
		return "刚刚"
	case d < time.Hour:
		return fmt.Sprintf("%d分钟前", int(d/time.Minute))
	case y1 == y2 && m1 == m2 && d1 == d2:
		return t.Format("15:04")
	case now.AddDate(0, 0, -1).Format("20060102") == t.Format("20060102"):
		return "昨天 " + t.Format("15:04")
	case y1 == y2:
		return fmt.Sprintf("%d月%d日", m1, d1)
	default:
		return fmt.Sprintf("%d年%d月%d日", y1, m1, d1)
	}
}

const pngSignature = "\x89PNG\r\n\x1a\n"

// A chunk includes the length, four-byte type, payload, and checksum.
func splitPNGChunk(data []byte) (chunk, rest []byte) {
	if len(data) < 12 {
		return nil, nil
	}
	size := binary.BigEndian.Uint32(data)
	if uint64(size) > uint64(len(data)-12) {
		return nil, nil
	}
	end := int(size) + 12
	return data[:end], data[end:]
}

func validPNGChunkCRC(chunk []byte) bool {
	return crc32.ChecksumIEEE(chunk[4:len(chunk)-4]) == binary.BigEndian.Uint32(chunk[len(chunk)-4:])
}

// Some CDN PNGs carry palette transparency alongside full per-pixel alpha.
// Remove the redundant chunk only for alpha color types and a valid checksum.
func stripPNGAlphaTransparency(data []byte) []byte {
	if !bytes.HasPrefix(data, []byte(pngSignature)) {
		return data
	}
	const signatureLen = len(pngSignature)
	header, rest := splitPNGChunk(data[signatureLen:])
	if len(header) != 25 || string(header[4:8]) != "IHDR" || (header[17] != 4 && header[17] != 6) {
		return data
	}
	var clean []byte
	for len(rest) > 0 {
		chunk, tail := splitPNGChunk(rest)
		if chunk == nil || string(chunk[4:8]) == "IDAT" {
			break
		}
		if string(chunk[4:8]) == "tRNS" && validPNGChunkCRC(chunk) {
			if clean == nil {
				clean = append([]byte(nil), data[:len(data)-len(rest)]...)
			}
		} else if clean != nil {
			clean = append(clean, chunk...)
		}
		rest = tail
	}
	if clean != nil {
		return append(clean, rest...)
	}
	return data
}
