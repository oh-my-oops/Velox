package handler

import (
	"net/http"

	"github.com/thawng/velox/internal/auth"
)

// GET /api/music/playlists
func (h *MusicHandler) ListPlaylists(w http.ResponseWriter, r *http.Request) {
	userID, _, ok := auth.UserFromContext(r.Context())
	if !ok {
		respondError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	playlists, err := h.playlists.List(r.Context(), userID)
	if err != nil {
		respondMusicError(w, err)
		return
	}
	respondJSON(w, http.StatusOK, playlists)
}

// POST /api/music/playlists {name, track_ids?}
func (h *MusicHandler) CreatePlaylist(w http.ResponseWriter, r *http.Request) {
	userID, _, ok := auth.UserFromContext(r.Context())
	if !ok {
		respondError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	var req struct {
		Name     string  `json:"name"`
		TrackIDs []int64 `json:"track_ids"`
	}
	if err := parseJSON(r, &req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	playlist, err := h.playlists.Create(r.Context(), userID, req.Name, req.TrackIDs)
	if err != nil {
		respondMusicError(w, err)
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
		respondMusicError(w, err)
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
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if err := h.playlists.Rename(r.Context(), id, userID, req.Name); err != nil {
		respondMusicError(w, err)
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
		respondMusicError(w, err)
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
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if err := h.playlists.AddTracks(r.Context(), id, userID, req.TrackIDs); err != nil {
		respondMusicError(w, err)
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
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if err := h.playlists.Reorder(r.Context(), id, userID, req.ItemIDs); err != nil {
		respondMusicError(w, err)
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
		respondError(w, http.StatusBadRequest, "invalid item id")
		return
	}
	if err := h.playlists.RemoveItem(r.Context(), id, userID, itemID); err != nil {
		respondMusicError(w, err)
		return
	}
	respondJSON(w, http.StatusNoContent, nil)
}

// playlistRequest reads the caller and the playlist id, answering the
// request itself when either is missing.
func playlistRequest(w http.ResponseWriter, r *http.Request) (userID, playlistID int64, ok bool) {
	userID, _, ok = auth.UserFromContext(r.Context())
	if !ok {
		respondError(w, http.StatusUnauthorized, "unauthorized")
		return 0, 0, false
	}
	playlistID, err := parseID(r, "id")
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid id")
		return 0, 0, false
	}
	return userID, playlistID, true
}
