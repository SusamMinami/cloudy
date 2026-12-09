package netease

import (
	"net/url"
	"strconv"
)

// Counts are how many listeners saved an album, commented on it and shared
// it.
type Counts struct {
	Saved    int `json:"subCount"`
	Comments int `json:"commentCount"`
	Shares   int `json:"shareCount"`
}

// AlbumCounts returns an album's counts.
func AlbumCounts(id int64) (Counts, error) {
	var res Counts
	err := get("/api/album/detail/dynamic", url.Values{"id": {strconv.FormatInt(id, 10)}}, &res)
	return res, err
}

// AlbumThread and PlaylistThread name the comments of an album and a
// playlist, as Track.Thread does a song's.
func AlbumThread(id int64) string    { return "R_AL_3_" + strconv.FormatInt(id, 10) }
func PlaylistThread(id int64) string { return "A_PL_0_" + strconv.FormatInt(id, 10) }

// URL is the album's page on the NetEase site.
func (al *Album) URL() string {
	return apiBase + "/album?id=" + strconv.FormatInt(al.ID, 10)
}
