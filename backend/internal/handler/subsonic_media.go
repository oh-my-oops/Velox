package handler

import (
	"errors"
	"net/http"
	"os"
	"strconv"
	"strings"

	"github.com/oh-my-oops/velox/internal/apperror"
	"github.com/oh-my-oops/velox/internal/model"
	"github.com/oh-my-oops/velox/internal/repository"
	"github.com/oh-my-oops/velox/internal/service"
)

// subsonicServiceErr turns a service failure into a Subsonic error: missing
// items are code 70, other expected failures keep their message.
func subsonicServiceErr(err error, what string) error {
	if errors.Is(err, service.ErrNotFound) {
		return errSubsonicNotFound(what)
	}
	if ae, ok := apperror.AsAppError(err); ok {
		if ae.StatusCode() == http.StatusNotFound {
			return errSubsonicNotFound(what)
		}
		return subsonicError{subsonicErrGeneric, ae.Message}
	}
	return err
}

// stream serves the original file (stream and download), with Range
// support for seeking. format and maxBitRate are ignored: no transcoding.
func (h *SubsonicHandler) stream(w http.ResponseWriter, r *http.Request, user *model.User) (*subsonicResponse, error) {
	id, err := formID(r, "id")
	if err != nil {
		return nil, err
	}
	if err = h.visible(r.Context(), user, repository.AccessMusicTrack, id, "Song"); err != nil {
		return nil, err
	}
	path, contentType, err := h.music.StreamFile(r.Context(), id, "")
	if err != nil {
		return nil, subsonicServiceErr(err, "Song")
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, errSubsonicNotFound("Song file")
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return nil, err
	}
	w.Header().Set("Content-Type", contentType)
	http.ServeContent(w, r, "", info.ModTime(), f)
	return nil, nil
}

// getCoverArt serves the cover of an album (al-<id>, or a bare number), an
// artist (ar-), a track (tr-, its album's) or a playlist (pl-, its first
// cover). size is ignored.
func (h *SubsonicHandler) getCoverArt(w http.ResponseWriter, r *http.Request, user *model.User) (*subsonicResponse, error) {
	raw := r.Form.Get("id")
	if raw == "" {
		return nil, errSubsonicMissing("id")
	}
	kind, num := coverAlbum, raw
	for _, prefix := range []string{coverAlbum, coverArtist, coverTrack, coverPlaylist} {
		if rest, ok := strings.CutPrefix(raw, prefix); ok {
			kind, num = prefix, rest
			break
		}
	}
	id, err := strconv.ParseInt(num, 10, 64)
	if err != nil {
		return nil, errSubsonicNotFound("Cover art")
	}

	ctx := r.Context()
	var imagePath string
	switch kind {
	case coverPlaylist:
		p, getErr := h.playlists.Get(ctx, id, user.ID)
		if getErr != nil {
			return nil, subsonicServiceErr(getErr, "Cover art")
		}
		for _, t := range p.Tracks {
			if t.CoverPath != "" {
				imagePath = t.CoverPath
				break
			}
		}
	default:
		item, itemType := repository.AccessMusicAlbum, repository.FavoriteAlbum
		switch kind {
		case coverArtist:
			item, itemType = repository.AccessMusicArtist, repository.FavoriteArtist
		case coverTrack:
			item, itemType = repository.AccessMusicTrack, repository.FavoriteTrack
		}
		if err = h.visible(ctx, user, item, id, "Cover art"); err != nil {
			return nil, err
		}
		if imagePath, err = h.music.CoverPath(ctx, itemType, id); err != nil {
			return nil, subsonicServiceErr(err, "Cover art")
		}
	}

	// local://<type>/<id>/<file>; covers are always stored locally.
	parts := strings.Split(strings.TrimPrefix(imagePath, "local://"), "/")
	if !strings.HasPrefix(imagePath, "local://") || len(parts) != 3 || strings.Contains(parts[2], "..") {
		return nil, errSubsonicNotFound("Cover art")
	}
	ownerID, err := strconv.ParseInt(parts[1], 10, 64)
	if err != nil {
		return nil, errSubsonicNotFound("Cover art")
	}
	f, err := os.Open(h.images.AbsPath(parts[0], ownerID, parts[2]))
	if err != nil {
		return nil, errSubsonicNotFound("Cover art")
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return nil, err
	}
	w.Header().Set("Cache-Control", "public, max-age=2592000") // 30 days
	http.ServeContent(w, r, parts[2], info.ModTime(), f)
	return nil, nil
}

// scrobble adds finished plays (submission=true, the default) to the
// listening history; "now playing" notices are accepted and dropped.
func (h *SubsonicHandler) scrobble(_ http.ResponseWriter, r *http.Request, user *model.User) (*subsonicResponse, error) {
	ids := formIDs(r, "id")
	if len(ids) == 0 {
		return nil, errSubsonicMissing("id")
	}
	if r.Form.Get("submission") != "false" {
		for _, id := range ids {
			if err := h.visible(r.Context(), user, repository.AccessMusicTrack, id, "Song"); err != nil {
				return nil, err
			}
			if err := h.music.RecordPlay(r.Context(), user.ID, id); err != nil {
				return nil, subsonicServiceErr(err, "Song")
			}
		}
	}
	return h.newResponse(), nil
}

// trackLyrics returns a track's lyrics, nil when there are none or the
// online lookup failed.
func (h *SubsonicHandler) trackLyrics(r *http.Request, id int64) (*model.MusicLyrics, error) {
	lyrics, err := h.music.Lyrics(r.Context(), id)
	if _, ok := apperror.AsAppError(err); ok {
		return nil, nil // LRCLIB failed: same as none
	}
	if err != nil {
		return nil, subsonicServiceErr(err, "Song")
	}
	return lyrics, nil
}

// getLyricsBySongID is OpenSubsonic's songLyrics extension.
func (h *SubsonicHandler) getLyricsBySongID(_ http.ResponseWriter, r *http.Request, user *model.User) (*subsonicResponse, error) {
	id, err := formID(r, "id")
	if err != nil {
		return nil, err
	}
	if err = h.visible(r.Context(), user, repository.AccessMusicTrack, id, "Song"); err != nil {
		return nil, err
	}
	track, err := h.music.GetTrack(r.Context(), id)
	if err != nil {
		return nil, subsonicServiceErr(err, "Song")
	}
	lyrics, err := h.trackLyrics(r, id)
	if err != nil {
		return nil, err
	}
	list := &subsonicLyricsList{StructuredLyrics: []subsonicStructuredLyrics{}}
	if lyrics != nil {
		sl := subsonicStructuredLyrics{
			DisplayArtist: track.ArtistName, DisplayTitle: track.Title, Lang: "xxx",
			Synced: lyrics.Synced, Line: make([]subsonicLyricsLine, len(lyrics.Lines)),
		}
		for i, l := range lyrics.Lines {
			sl.Line[i].Value = l.Text
			if lyrics.Synced {
				ms := int64(l.Time * 1000)
				sl.Line[i].Start = &ms
			}
		}
		list.StructuredLyrics = append(list.StructuredLyrics, sl)
	}
	resp := h.newResponse()
	resp.LyricsList = list
	return resp, nil
}

// getLyrics finds the song by artist and title and returns its lyrics as
// plain text (an empty element when there are none).
func (h *SubsonicHandler) getLyrics(_ http.ResponseWriter, r *http.Request, user *model.User) (*subsonicResponse, error) {
	artist, title := r.Form.Get("artist"), r.Form.Get("title")
	resp := h.newResponse()
	resp.Lyrics = &subsonicLyrics{Artist: artist, Title: title}
	if title == "" {
		return resp, nil
	}
	tracks, _, err := h.music.ListTracks(r.Context(), repository.MusicTrackFilter{
		AccessUserID: user.ID, Search: title, Limit: service.MaxMusicPageSize,
	})
	if err != nil {
		return nil, err
	}
	for _, t := range tracks {
		if !strings.EqualFold(t.Title, title) || (artist != "" && !strings.EqualFold(t.ArtistName, artist)) {
			continue
		}
		lyrics, err := h.trackLyrics(r, t.ID)
		if err != nil {
			return nil, err
		}
		if lyrics != nil {
			lines := make([]string, len(lyrics.Lines))
			for i, l := range lyrics.Lines {
				lines[i] = l.Text
			}
			resp.Lyrics.Value = strings.Join(lines, "\n")
		}
		break
	}
	return resp, nil
}

// starTargets reads the id (songs), albumId and artistId parameters and
// checks the user may see each item.
func (h *SubsonicHandler) starTargets(r *http.Request, user *model.User) (map[string][]int64, error) {
	targets := map[string][]int64{
		repository.FavoriteTrack:  formIDs(r, "id"),
		repository.FavoriteAlbum:  formIDs(r, "albumId"),
		repository.FavoriteArtist: formIDs(r, "artistId"),
	}
	access := map[string]repository.AccessItem{
		repository.FavoriteTrack:  repository.AccessMusicTrack,
		repository.FavoriteAlbum:  repository.AccessMusicAlbum,
		repository.FavoriteArtist: repository.AccessMusicArtist,
	}
	total := 0
	for itemType, ids := range targets {
		total += len(ids)
		for _, id := range ids {
			if err := h.visible(r.Context(), user, access[itemType], id, "Item"); err != nil {
				return nil, err
			}
		}
	}
	if total == 0 {
		return nil, errSubsonicMissing("id")
	}
	return targets, nil
}

func (h *SubsonicHandler) star(_ http.ResponseWriter, r *http.Request, user *model.User) (*subsonicResponse, error) {
	targets, err := h.starTargets(r, user)
	if err != nil {
		return nil, err
	}
	for itemType, ids := range targets {
		if err := h.music.Star(r.Context(), user.ID, itemType, ids); err != nil {
			return nil, err
		}
	}
	return h.newResponse(), nil
}

func (h *SubsonicHandler) unstar(_ http.ResponseWriter, r *http.Request, user *model.User) (*subsonicResponse, error) {
	targets, err := h.starTargets(r, user)
	if err != nil {
		return nil, err
	}
	for itemType, ids := range targets {
		if err := h.music.Unstar(r.Context(), user.ID, itemType, ids); err != nil {
			return nil, err
		}
	}
	return h.newResponse(), nil
}

func (h *SubsonicHandler) getStarred2(_ http.ResponseWriter, r *http.Request, user *model.User) (*subsonicResponse, error) {
	ctx := r.Context()
	folder := int64(formInt(r, "musicFolderId", 0))
	limit := service.MaxMusicPageSize

	artists, _, err := h.music.ListArtists(ctx, repository.MusicArtistFilter{AccessUserID: user.ID, LibraryID: folder, StarredBy: user.ID, Limit: limit})
	if err != nil {
		return nil, err
	}
	albums, _, err := h.music.ListAlbums(ctx, repository.MusicAlbumFilter{AccessUserID: user.ID, LibraryID: folder, StarredBy: user.ID, Limit: limit})
	if err != nil {
		return nil, err
	}
	tracks, _, err := h.music.ListTracks(ctx, repository.MusicTrackFilter{AccessUserID: user.ID, LibraryID: folder, StarredBy: user.ID, Limit: limit})
	if err != nil {
		return nil, err
	}

	result := &subsonicSearchResult{}
	if result.Artist, err = h.toArtists(ctx, user, artists); err != nil {
		return nil, err
	}
	if result.Album, err = h.toAlbums(ctx, user, albums); err != nil {
		return nil, err
	}
	if result.Song, err = h.toSongs(ctx, user, tracks); err != nil {
		return nil, err
	}
	resp := h.newResponse()
	resp.Starred2 = result
	return resp, nil
}
