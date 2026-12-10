package netease

import (
	"fmt"
	"strconv"
)

// FM modes: what the personal FM picks songs by.
const (
	FMDefault  = "DEFAULT"  // the listener's taste
	FMFamiliar = "FAMILIAR" // songs like those they know
	FMExplore  = "EXPLORE"  // songs new to them
)

// PersonalFM returns the next few songs of the listener's personal FM, in
// mode. It asks the desktop client's API, which carries the session.
func PersonalFM(mode string) ([]Track, error) {
	var res struct {
		Code int `json:"code"`
		Data []struct {
			ID int64 `json:"id"`
		} `json:"data"`
	}
	data := map[string]any{"mode": mode, "limit": 3}
	if err := eapiPost("/api/v1/radio/get", data, &res); err != nil {
		return nil, err
	}
	if res.Code != 200 {
		return nil, fmt.Errorf("netease: personal FM: code %d", res.Code)
	}
	// The radio names its songs' fields as the older APIs do: their
	// details say them, with what the listener may play.
	ids := make([]int64, len(res.Data))
	for i, d := range res.Data {
		ids[i] = d.ID
	}
	return SongDetails(ids)
}

// FMTrash tells the personal FM the listener does not like a song, which
// it plays no more.
func FMTrash(id int64) error {
	var res struct {
		Code int `json:"code"`
	}
	data := map[string]any{"songId": strconv.FormatInt(id, 10), "alg": "RT", "time": "25"}
	if err := eapiPost("/api/radio/trash/add", data, &res); err != nil {
		return err
	}
	if res.Code != 200 {
		return fmt.Errorf("netease: FM trash: code %d", res.Code)
	}
	return nil
}

// HeartMode returns songs like one of the listener's liked songs, by the
// heart mode (心动模式) of their liked songs, the playlist pid: from song
// on, picked after start, the song the mode began with.
func HeartMode(song, start, pid int64) ([]Track, error) {
	var res struct {
		Code int `json:"code"`
		Data []struct {
			SongInfo *Track `json:"songInfo"`
		} `json:"data"`
	}
	data := map[string]any{
		"songId":       strconv.FormatInt(song, 10),
		"startMusicId": strconv.FormatInt(start, 10),
		"playlistId":   strconv.FormatInt(pid, 10),
		"type":         "fromPlayOne",
		"count":        1,
	}
	if err := eapiPost("/api/playmode/intelligence/list", data, &res); err != nil {
		return nil, err
	}
	if res.Code != 200 {
		return nil, fmt.Errorf("netease: heart mode: code %d", res.Code)
	}
	var tracks []Track
	for _, d := range res.Data {
		if d.SongInfo != nil {
			tracks = append(tracks, *d.SongInfo)
		}
	}
	detailPrivileges(tracks)
	return tracks, nil
}
