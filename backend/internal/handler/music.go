package handler

import (
	"errors"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/oh-my-oops/velox/internal/apperror"
	"github.com/oh-my-oops/velox/internal/apperror/autherr"
	"github.com/oh-my-oops/velox/internal/apperror/musicerr"
	"github.com/oh-my-oops/velox/internal/auth"
	"github.com/oh-my-oops/velox/internal/repository"
	"github.com/oh-my-oops/velox/internal/service"
)

// musicStreamKeyTTL is how long a web player's api_key lasts. <audio> can't
// send headers, and the 15-minute JWT would expire mid-album.
const musicStreamKeyTTL = 6 * time.Hour

type MusicHandler struct {
	svc       *service.MusicService
	playlists *service.MusicPlaylistService
	apiKeys   *auth.APIKeyStore
}

func NewMusicHandler(svc *service.MusicService, playlists *service.MusicPlaylistService, apiKeys *auth.APIKeyStore) *MusicHandler {
	return &MusicHandler{svc: svc, playlists: playlists, apiKeys: apiKeys}
}

// RegisterRoutes registers the music API. visible wraps a route so it only
// serves an item of a library the signed-in user may see.
func (h *MusicHandler) RegisterRoutes(mux *http.ServeMux, visible func(repository.AccessItem, string) func(http.Handler) http.Handler) {
	album := visible(repository.AccessMusicAlbum, "id")
	artist := visible(repository.AccessMusicArtist, "id")
	track := visible(repository.AccessMusicTrack, "id")
	mux.HandleFunc("GET /api/music/albums", h.ListAlbums)
	mux.Handle("GET /api/music/albums/{id}", album(http.HandlerFunc(h.GetAlbum)))
	mux.HandleFunc("GET /api/music/artists", h.ListArtists)
	mux.Handle("GET /api/music/artists/{id}", artist(http.HandlerFunc(h.GetArtist)))
	mux.HandleFunc("GET /api/music/tracks", h.ListTracks)
	mux.Handle("GET /api/music/tracks/{id}", track(http.HandlerFunc(h.GetTrack)))
	mux.Handle("GET /api/music/tracks/{id}/stream", track(http.HandlerFunc(h.StreamTrack)))
	mux.Handle("GET /api/music/tracks/{id}/lyrics", track(http.HandlerFunc(h.GetLyrics)))
	mux.Handle("POST /api/music/tracks/{id}/plays", track(http.HandlerFunc(h.RecordPlay)))
	mux.HandleFunc("DELETE /api/music/plays", h.ClearPlays)
	mux.HandleFunc("POST /api/music/stream-key", h.CreateStreamKey)
	mux.HandleFunc("GET /api/music/autoeq", h.SearchHeadphones)
	mux.HandleFunc("GET /api/music/autoeq/profile", h.GetHeadphoneProfile)

	mux.HandleFunc("GET /api/music/playlists", h.ListPlaylists)
	mux.HandleFunc("POST /api/music/playlists", h.CreatePlaylist)
	mux.HandleFunc("GET /api/music/playlists/{id}", h.GetPlaylist)
	mux.HandleFunc("PATCH /api/music/playlists/{id}", h.RenamePlaylist)
	mux.HandleFunc("DELETE /api/music/playlists/{id}", h.DeletePlaylist)
	mux.HandleFunc("POST /api/music/playlists/{id}/tracks", h.AddPlaylistTracks)
	mux.HandleFunc("PUT /api/music/playlists/{id}/tracks", h.ReorderPlaylist)
	mux.HandleFunc("DELETE /api/music/playlists/{id}/tracks/{itemId}", h.RemovePlaylistItem)
}

// GET /api/music/albums?library_id&artist_id&search&quality&sort&page&pageSize (or limit&offset)
func (h *MusicHandler) ListAlbums(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	quality, err := musicQuality(r)
	if err != nil {
		respondErr(w, r, err)
		return
	}
	userID, _, _ := auth.UserFromContext(r.Context())
	limit, offset := musicPage(r)
	albums, total, err := h.svc.ListAlbums(r.Context(), repository.MusicAlbumFilter{
		LibraryID:    int64(parseIntQuery(r, "library_id", 0)),
		AccessUserID: userID,
		ArtistID:     int64(parseIntQuery(r, "artist_id", 0)),
		Search:       q.Get("search"),
		Quality:      quality,
		Sort:         q.Get("sort"),
		Limit:        limit,
		Offset:       offset,
	})
	if err != nil {
		respondErr(w, r, fmt.Errorf("list music albums: %w", err))
		return
	}
	respondPage(w, albums, limit, offset, total)
}

// GET /api/music/albums/{id}
func (h *MusicHandler) GetAlbum(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r, "id")
	if err != nil {
		respondErr(w, r, apperror.Validation("id", "invalid id"))
		return
	}
	userID, _, _ := auth.UserFromContext(r.Context())
	album, err := h.svc.GetAlbum(r.Context(), id, userID)
	if err != nil {
		respondErr(w, r, musicError(err, musicerr.AlbumNotFound()))
		return
	}
	respondJSON(w, http.StatusOK, album)
}

// GET /api/music/artists?library_id&search&sort&page&pageSize (or limit&offset)
func (h *MusicHandler) ListArtists(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	userID, _, _ := auth.UserFromContext(r.Context())
	limit, offset := musicPage(r)
	artists, total, err := h.svc.ListArtists(r.Context(), repository.MusicArtistFilter{
		LibraryID:    int64(parseIntQuery(r, "library_id", 0)),
		AccessUserID: userID,
		Search:       q.Get("search"),
		Sort:         q.Get("sort"),
		Limit:        limit,
		Offset:       offset,
	})
	if err != nil {
		respondErr(w, r, fmt.Errorf("list music artists: %w", err))
		return
	}
	respondPage(w, artists, limit, offset, total)
}

// GET /api/music/artists/{id}
func (h *MusicHandler) GetArtist(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r, "id")
	if err != nil {
		respondErr(w, r, apperror.Validation("id", "invalid id"))
		return
	}
	artist, err := h.svc.GetArtist(r.Context(), id)
	if err != nil {
		respondErr(w, r, musicError(err, musicerr.ArtistNotFound()))
		return
	}
	respondJSON(w, http.StatusOK, artist)
}

// GET /api/music/tracks?library_id&album_id&artist_id&search&quality&sort&page&pageSize (or limit&offset)
// sort=recent and sort=most_played list the signed-in user's listening history.
func (h *MusicHandler) ListTracks(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	quality, err := musicQuality(r)
	if err != nil {
		respondErr(w, r, err)
		return
	}
	userID, _, _ := auth.UserFromContext(r.Context())
	limit, offset := musicPage(r)
	filter := repository.MusicTrackFilter{
		LibraryID:    int64(parseIntQuery(r, "library_id", 0)),
		AccessUserID: userID,
		AlbumID:      int64(parseIntQuery(r, "album_id", 0)),
		ArtistID:     int64(parseIntQuery(r, "artist_id", 0)),
		Search:       q.Get("search"),
		Quality:      quality,
		Sort:         q.Get("sort"),
		Limit:        limit,
		Offset:       offset,
	}
	if filter.Sort == "recent" || filter.Sort == "most_played" {
		if userID == 0 {
			respondErr(w, r, autherr.Unauthorized())
			return
		}
		filter.PlayedBy = userID
	}
	tracks, total, err := h.svc.ListTracks(r.Context(), filter)
	if err != nil {
		respondErr(w, r, fmt.Errorf("list music tracks: %w", err))
		return
	}
	respondPage(w, tracks, limit, offset, total)
}

// GET /api/music/tracks/{id}
func (h *MusicHandler) GetTrack(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r, "id")
	if err != nil {
		respondErr(w, r, apperror.Validation("id", "invalid id"))
		return
	}
	track, err := h.svc.GetTrack(r.Context(), id)
	if err != nil {
		respondErr(w, r, musicError(err, musicerr.TrackNotFound()))
		return
	}
	respondJSON(w, http.StatusOK, track)
}

// StreamTrack serves the audio file, with Range support.
// GET /api/music/tracks/{id}/stream[?format=flac]
func (h *MusicHandler) StreamTrack(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r, "id")
	if err != nil {
		respondErr(w, r, apperror.Validation("id", "invalid id"))
		return
	}
	path, contentType, err := h.svc.StreamFile(r.Context(), id, r.URL.Query().Get("format"))
	if err != nil {
		respondErr(w, r, musicError(err, musicerr.TrackNotFound()))
		return
	}

	f, err := os.Open(path)
	if err != nil {
		// Deleted since the last scan.
		respondErr(w, r, musicerr.FileNotFound())
		return
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		respondErr(w, r, fmt.Errorf("stat track file: %w", err))
		return
	}

	w.Header().Set("Content-Type", contentType)
	http.ServeContent(w, r, "", info.ModTime(), f)
}

// GET /api/music/tracks/{id}/lyrics — data is null when there are none,
// 502 MUSIC:10012 when the online lookup failed.
func (h *MusicHandler) GetLyrics(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r, "id")
	if err != nil {
		respondErr(w, r, apperror.Validation("id", "invalid id"))
		return
	}
	lyrics, err := h.svc.Lyrics(r.Context(), id)
	if err != nil {
		respondErr(w, r, musicError(err, musicerr.TrackNotFound()))
		return
	}
	respondJSON(w, http.StatusOK, lyrics)
}

// SearchHeadphones finds headphones that have an EQ profile (AutoEq): at
// most 50, none for an empty search. 502 MUSIC:10013 when the list can't be
// downloaded.
// GET /api/music/autoeq?search=
func (h *MusicHandler) SearchHeadphones(w http.ResponseWriter, r *http.Request) {
	list, err := h.svc.SearchHeadphones(r.Context(), r.URL.Query().Get("search"))
	if err != nil {
		respondErr(w, r, fmt.Errorf("search headphones: %w", err))
		return
	}
	respondJSON(w, http.StatusOK, list)
}

// GetHeadphoneProfile returns the EQ profile of a headphone found by
// SearchHeadphones. 404 MUSIC:10014 for a path that isn't listed.
// GET /api/music/autoeq/profile?path=
func (h *MusicHandler) GetHeadphoneProfile(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Query().Get("path")
	if path == "" {
		respondErr(w, r, apperror.Validation("path", "path is required"))
		return
	}
	profile, err := h.svc.HeadphoneProfile(r.Context(), path)
	if err != nil {
		respondErr(w, r, fmt.Errorf("headphone profile: %w", err))
		return
	}
	respondJSON(w, http.StatusOK, profile)
}

// RecordPlay adds a play to the signed-in user's listening history. Clients
// send it once a track has played for half its length or four minutes.
// POST /api/music/tracks/{id}/plays
func (h *MusicHandler) RecordPlay(w http.ResponseWriter, r *http.Request) {
	userID, _, ok := auth.UserFromContext(r.Context())
	if !ok {
		respondErr(w, r, autherr.Unauthorized())
		return
	}
	id, err := parseID(r, "id")
	if err != nil {
		respondErr(w, r, apperror.Validation("id", "invalid id"))
		return
	}
	if err := h.svc.RecordPlay(r.Context(), userID, id); err != nil {
		respondErr(w, r, musicError(err, musicerr.TrackNotFound()))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ClearPlays deletes the signed-in user's listening history.
// DELETE /api/music/plays
func (h *MusicHandler) ClearPlays(w http.ResponseWriter, r *http.Request) {
	userID, _, ok := auth.UserFromContext(r.Context())
	if !ok {
		respondErr(w, r, autherr.Unauthorized())
		return
	}
	if err := h.svc.ClearPlays(r.Context(), userID); err != nil {
		respondErr(w, r, fmt.Errorf("clear plays: %w", err))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// CreateStreamKey issues an api_key for <audio> stream URLs.
// POST /api/music/stream-key
func (h *MusicHandler) CreateStreamKey(w http.ResponseWriter, r *http.Request) {
	userID, isAdmin, ok := auth.UserFromContext(r.Context())
	if !ok {
		respondErr(w, r, autherr.Unauthorized())
		return
	}
	key := h.apiKeys.Generate(userID, isAdmin, musicStreamKeyTTL)
	respondJSON(w, http.StatusOK, map[string]any{
		"api_key":    key,
		"expires_in": int(musicStreamKeyTTL.Seconds()),
	})
}

// musicQuality reads the quality filter of a music list: "", "lossless" or "hires".
func musicQuality(r *http.Request) (string, error) {
	switch quality := r.URL.Query().Get("quality"); quality {
	case "", "lossless", "hires":
		return quality, nil
	}
	return "", apperror.Validation("quality", "quality must be lossless or hires")
}

// musicPage reads which page of a music list the client wants, with the page
// size the music service applies.
func musicPage(r *http.Request) (limit, offset int) {
	limit, offset = pageRequest(r, service.DefaultMusicPageSize, service.MaxMusicPageSize)
	return service.ClampMusicLimit(limit), offset
}

// musicError is the error a failed music request answers with: notFound when
// the item it is about is missing. The services' own AppErrors (bad playlist
// name, unknown track, ...) go out as they are; anything else is a 500.
func musicError(err error, notFound apperror.AppError) error {
	if errors.Is(err, service.ErrNotFound) {
		return notFound
	}
	return fmt.Errorf("music: %w", err)
}
