package handler

import (
	"fmt"
	"net/http"

	"github.com/oh-my-oops/velox/internal/apperror"
	"github.com/oh-my-oops/velox/internal/apperror/autherr"
	"github.com/oh-my-oops/velox/internal/apperror/musicerr"
	"github.com/oh-my-oops/velox/internal/auth"
)

// GET /api/music/playlists
func (h *MusicHandler) ListPlaylists(w http.ResponseWriter, r *http.Request) {
	userID, _, ok := auth.UserFromContext(r.Context())
	if !ok {
		respondErr(w, r, autherr.Unauthorized())
		return
	}
	playlists, err := h.playlists.List(r.Context(), userID)
	if err != nil {
		respondErr(w, r, fmt.Errorf("list music playlists: %w", err))
		return
	}
	respondJSON(w, http.StatusOK, playlists)
}

// POST /api/music/playlists {name, track_ids?}
func (h *MusicHandler) CreatePlaylist(w http.ResponseWriter, r *http.Request) {
	userID, _, ok := auth.UserFromContext(r.Context())
	if !ok {
		respondErr(w, r, autherr.Unauthorized())
		return
	}
	var req struct {
		Name     string  `json:"name"`
		TrackIDs []int64 `json:"track_ids"`
	}
	if err := parseJSON(r, &req); err != nil {
		respondErr(w, r, apperror.Validation("body", "invalid request body"))
		return
	}
	playlist, err := h.playlists.Create(r.Context(), userID, req.Name, req.TrackIDs)
	if err != nil {
		respondErr(w, r, musicError(err, musicerr.PlaylistNotFound()))
		return
	}
	respondJSON(w, http.StatusCreated, playlist)
}

// GET /api/music/playlists/{id}
func (h *MusicHandler) GetPlaylist(w http.ResponseWriter, r *http.Request) {
	userID, id, ok := playlistRequest(w, r)
	if !ok {
		return
	}
	playlist, err := h.playlists.Get(r.Context(), id, userID)
	if err != nil {
		respondErr(w, r, musicError(err, musicerr.PlaylistNotFound()))
		return
	}
	respondJSON(w, http.StatusOK, playlist)
}

// PATCH /api/music/playlists/{id} {name}
func (h *MusicHandler) RenamePlaylist(w http.ResponseWriter, r *http.Request) {
	userID, id, ok := playlistRequest(w, r)
	if !ok {
		return
	}
	var req struct {
		Name string `json:"name"`
	}
	if err := parseJSON(r, &req); err != nil {
		respondErr(w, r, apperror.Validation("body", "invalid request body"))
		return
	}
	if err := h.playlists.Rename(r.Context(), id, userID, req.Name); err != nil {
		respondErr(w, r, musicError(err, musicerr.PlaylistNotFound()))
		return
	}
	respondJSON(w, http.StatusNoContent, nil)
}

// DELETE /api/music/playlists/{id}
func (h *MusicHandler) DeletePlaylist(w http.ResponseWriter, r *http.Request) {
	userID, id, ok := playlistRequest(w, r)
	if !ok {
		return
	}
	if err := h.playlists.Delete(r.Context(), id, userID); err != nil {
		respondErr(w, r, musicError(err, musicerr.PlaylistNotFound()))
		return
	}
	respondJSON(w, http.StatusNoContent, nil)
}

// POST /api/music/playlists/{id}/tracks {track_ids}
func (h *MusicHandler) AddPlaylistTracks(w http.ResponseWriter, r *http.Request) {
	userID, id, ok := playlistRequest(w, r)
	if !ok {
		return
	}
	var req struct {
		TrackIDs []int64 `json:"track_ids"`
	}
	if err := parseJSON(r, &req); err != nil {
		respondErr(w, r, apperror.Validation("body", "invalid request body"))
		return
	}
	if err := h.playlists.AddTracks(r.Context(), id, userID, req.TrackIDs); err != nil {
		respondErr(w, r, musicError(err, musicerr.PlaylistNotFound()))
		return
	}
	respondJSON(w, http.StatusNoContent, nil)
}

// PUT /api/music/playlists/{id}/tracks {item_ids}
func (h *MusicHandler) ReorderPlaylist(w http.ResponseWriter, r *http.Request) {
	userID, id, ok := playlistRequest(w, r)
	if !ok {
		return
	}
	var req struct {
		ItemIDs []int64 `json:"item_ids"`
	}
	if err := parseJSON(r, &req); err != nil {
		respondErr(w, r, apperror.Validation("body", "invalid request body"))
		return
	}
	if err := h.playlists.Reorder(r.Context(), id, userID, req.ItemIDs); err != nil {
		respondErr(w, r, musicError(err, musicerr.PlaylistNotFound()))
		return
	}
	respondJSON(w, http.StatusNoContent, nil)
}

// DELETE /api/music/playlists/{id}/tracks/{itemId}
func (h *MusicHandler) RemovePlaylistItem(w http.ResponseWriter, r *http.Request) {
	userID, id, ok := playlistRequest(w, r)
	if !ok {
		return
	}
	itemID, err := parseID(r, "itemId")
	if err != nil {
		respondErr(w, r, apperror.Validation("itemId", "invalid item id"))
		return
	}
	if err := h.playlists.RemoveItem(r.Context(), id, userID, itemID); err != nil {
		respondErr(w, r, musicError(err, musicerr.PlaylistNotFound()))
		return
	}
	respondJSON(w, http.StatusNoContent, nil)
}

// playlistRequest reads the caller and the playlist id, answering the
// request itself when either is missing.
func playlistRequest(w http.ResponseWriter, r *http.Request) (userID, playlistID int64, ok bool) {
	userID, _, ok = auth.UserFromContext(r.Context())
	if !ok {
		respondErr(w, r, autherr.Unauthorized())
		return 0, 0, false
	}
	playlistID, err := parseID(r, "id")
	if err != nil {
		respondErr(w, r, apperror.Validation("id", "invalid id"))
		return 0, 0, false
	}
	return userID, playlistID, true
}
