package netease

import (
	"net/url"
	"strconv"
)

// Counts are how many listeners saved an album and shared it.
type Counts struct {
	Saved  int `json:"subCount"`
	Shares int `json:"shareCount"`
}

// AlbumCounts returns an album's counts.
func AlbumCounts(id int64) (Counts, error) {
	var res Counts
	err := get("/api/album/detail/dynamic", url.Values{"id": {strconv.FormatInt(id, 10)}}, &res)
	return res, err
}

// URL is the album's page on the NetEase site.
func (al *Album) URL() string {
	return apiBase + "/album?id=" + strconv.FormatInt(al.ID, 10)
}
