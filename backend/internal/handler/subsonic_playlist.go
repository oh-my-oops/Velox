package handler

import (
	"net/http"
	"strings"

	"github.com/oh-my-oops/velox/internal/model"
)

func toSubsonicPlaylist(p model.MusicPlaylist, owner string) subsonicPlaylist {
	out := subsonicPlaylist{
		ID: subsonicID(p.ID), Name: p.Name, Owner: owner,
		SongCount: p.TrackCount, Duration: int(p.Duration),
		Created: subsonicTime(p.CreatedAt), Changed: subsonicTime(p.UpdatedAt),
	}
	if len(p.Covers) > 0 {
		out.CoverArt = coverPlaylist + out.ID
	}
	return out
}

// playlistResponse answers with one playlist and its songs.
func (h *SubsonicHandler) playlistResponse(r *http.Request, user *model.User, id int64) (*subsonicResponse, error) {
	p, err := h.playlists.Get(r.Context(), id, user.ID)
	if err != nil {
		return nil, subsonicServiceErr(err, "Playlist")
	}
	tracks := make([]model.MusicTrack, len(p.Tracks))
	for i, item := range p.Tracks {
		tracks[i] = item.MusicTrack
	}
	out := toSubsonicPlaylist(p.MusicPlaylist, user.Username)
	if out.Entry, err = h.toSongs(r.Context(), user, tracks); err != nil {
		return nil, err
	}
	resp := h.newResponse()
	resp.Playlist = &out
	return resp, nil
}

// getPlaylists lists the user's own playlists; Velox has no public ones.
func (h *SubsonicHandler) getPlaylists(_ http.ResponseWriter, r *http.Request, user *model.User) (*subsonicResponse, error) {
	if name := r.Form.Get("username"); name != "" && !strings.EqualFold(name, user.Username) {
		return nil, subsonicError{50, "Only your own playlists can be listed"}
	}
	playlists, err := h.playlists.List(r.Context(), user.ID)
	if err != nil {
		return nil, err
	}
	out := make([]subsonicPlaylist, len(playlists))
	for i, p := range playlists {
		out[i] = toSubsonicPlaylist(p, user.Username)
	}
	resp := h.newResponse()
	resp.Playlists = &subsonicPlaylists{Playlist: out}
	return resp, nil
}

func (h *SubsonicHandler) getPlaylist(_ http.ResponseWriter, r *http.Request, user *model.User) (*subsonicResponse, error) {
	id, err := formID(r, "id")
	if err != nil {
		return nil, err
	}
	return h.playlistResponse(r, user, id)
}

// createPlaylist makes a playlist from name and songId, or with playlistId
// replaces the songs of an existing one.
func (h *SubsonicHandler) createPlaylist(_ http.ResponseWriter, r *http.Request, user *model.User) (*subsonicResponse, error) {
	ctx := r.Context()
	songIDs := formIDs(r, "songId")

	if r.Form.Get("playlistId") == "" {
		name := r.Form.Get("name")
		if name == "" {
			return nil, errSubsonicMissing("name")
		}
		p, err := h.playlists.Create(ctx, user.ID, name, songIDs)
		if err != nil {
			return nil, subsonicServiceErr(err, "Song")
		}
		return h.playlistResponse(r, user, p.ID)
	}

	id, err := formID(r, "playlistId")
	if err != nil {
		return nil, err
	}
	p, err := h.playlists.Get(ctx, id, user.ID)
	if err != nil {
		return nil, subsonicServiceErr(err, "Playlist")
	}
	if name := r.Form.Get("name"); name != "" && name != p.Name {
		if err := h.playlists.Rename(ctx, id, user.ID, name); err != nil {
			return nil, subsonicServiceErr(err, "Playlist")
		}
	}
	for _, item := range p.Tracks {
		if err := h.playlists.RemoveItem(ctx, id, user.ID, item.ItemID); err != nil {
			return nil, subsonicServiceErr(err, "Playlist")
		}
	}
	if len(songIDs) > 0 {
		if err := h.playlists.AddTracks(ctx, id, user.ID, songIDs); err != nil {
			return nil, subsonicServiceErr(err, "Song")
		}
	}
	return h.playlistResponse(r, user, id)
}

// updatePlaylist renames, removes songs by their position before the call
// (songIndexToRemove), then appends songIdToAdd. comment and public are
// ignored: Velox playlists have neither.
func (h *SubsonicHandler) updatePlaylist(_ http.ResponseWriter, r *http.Request, user *model.User) (*subsonicResponse, error) {
	ctx := r.Context()
	id, err := formID(r, "playlistId")
	if err != nil {
		return nil, err
	}
	p, err := h.playlists.Get(ctx, id, user.ID)
	if err != nil {
		return nil, subsonicServiceErr(err, "Playlist")
	}
	if name := r.Form.Get("name"); name != "" && name != p.Name {
		if err := h.playlists.Rename(ctx, id, user.ID, name); err != nil {
			return nil, subsonicServiceErr(err, "Playlist")
		}
	}
	removed := map[int64]bool{}
	for _, idx := range formIDs(r, "songIndexToRemove") {
		if idx < 0 || idx >= int64(len(p.Tracks)) {
			return nil, errSubsonicNotFound("Playlist entry")
		}
		itemID := p.Tracks[idx].ItemID
		if removed[itemID] {
			continue
		}
		removed[itemID] = true
		if err := h.playlists.RemoveItem(ctx, id, user.ID, itemID); err != nil {
			return nil, subsonicServiceErr(err, "Playlist")
		}
	}
	if add := formIDs(r, "songIdToAdd"); len(add) > 0 {
		if err := h.playlists.AddTracks(ctx, id, user.ID, add); err != nil {
			return nil, subsonicServiceErr(err, "Song")
		}
	}
	return h.newResponse(), nil
}

func (h *SubsonicHandler) deletePlaylist(_ http.ResponseWriter, r *http.Request, user *model.User) (*subsonicResponse, error) {
	id, err := formID(r, "id")
	if err != nil {
		return nil, err
	}
	if err := h.playlists.Delete(r.Context(), id, user.ID); err != nil {
		return nil, subsonicServiceErr(err, "Playlist")
	}
	return h.newResponse(), nil
}
