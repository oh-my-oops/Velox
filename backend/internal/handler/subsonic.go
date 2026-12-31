package handler

import (
	"context"
	"encoding/json"
	"encoding/xml"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/oh-my-oops/velox/internal/model"
	"github.com/oh-my-oops/velox/internal/repository"
	"github.com/oh-my-oops/velox/internal/service"
	"github.com/oh-my-oops/velox/internal/storage"
)

// subsonicAPIVersion is the Subsonic API version Velox speaks, with the
// OpenSubsonic additions it lists in getOpenSubsonicExtensions.
const subsonicAPIVersion = "1.16.1"

// Subsonic error codes.
const (
	subsonicErrGeneric       = 0
	subsonicErrMissingParam  = 10
	subsonicErrBadCredential = 40
	subsonicErrTokenAuth     = 41
	subsonicErrNotFound      = 70
)

// subsonicError is a failure the client gets as a Subsonic error element.
type subsonicError struct {
	code int
	msg  string
}

func (e subsonicError) Error() string { return e.msg }

func errSubsonicMissing(param string) error {
	return subsonicError{subsonicErrMissingParam, "Required parameter is missing: " + param}
}

func errSubsonicNotFound(what string) error {
	return subsonicError{subsonicErrNotFound, what + " not found"}
}

// subsonicEndpoint answers one Subsonic call for an authenticated user. A nil
// response with a nil error means it wrote the body itself (stream, cover art).
type subsonicEndpoint func(w http.ResponseWriter, r *http.Request, user *model.User) (*subsonicResponse, error)

// SubsonicHandler serves the Subsonic API (1.16.1 + OpenSubsonic) at /rest/,
// so Subsonic music apps can play the music libraries. It does its own sign
// in: the requests carry Subsonic credentials, not a Velox token.
type SubsonicHandler struct {
	auth          *service.AuthService
	music         *service.MusicService
	playlists     *service.MusicPlaylistService
	images        *storage.ImageStorage
	canSee        func(ctx context.Context, userID int64, item repository.AccessItem, id int64) (bool, error)
	libraries     *service.LibraryService
	serverVersion string
	endpoints     map[string]subsonicEndpoint
}

func NewSubsonicHandler(
	authSvc *service.AuthService,
	music *service.MusicService,
	playlists *service.MusicPlaylistService,
	images *storage.ImageStorage,
	canSee func(ctx context.Context, userID int64, item repository.AccessItem, id int64) (bool, error),
	libraries *service.LibraryService,
	serverVersion string,
) *SubsonicHandler {
	h := &SubsonicHandler{
		auth: authSvc, music: music, playlists: playlists, images: images,
		canSee: canSee, libraries: libraries, serverVersion: serverVersion,
	}
	h.endpoints = map[string]subsonicEndpoint{
		"ping":                      h.ping,
		"getLicense":                h.getLicense,
		"getOpenSubsonicExtensions": h.getOpenSubsonicExtensions,
		"getUser":                   h.getUser,
		"getMusicFolders":           h.getMusicFolders,
		"getArtists":                h.getArtists,
		"getArtist":                 h.getArtist,
		"getAlbum":                  h.getAlbum,
		"getSong":                   h.getSong,
		"getGenres":                 h.getGenres,
		"getAlbumList2":             h.getAlbumList2,
		"getRandomSongs":            h.getRandomSongs,
		"getSongsByGenre":           h.getSongsByGenre,
		"getSimilarSongs2":          h.getSimilarSongs2,
		"search3":                   h.search3,
		"stream":                    h.stream,
		"download":                  h.stream,
		"getCoverArt":               h.getCoverArt,
		"scrobble":                  h.scrobble,
		"getLyrics":                 h.getLyrics,
		"getLyricsBySongId":         h.getLyricsBySongID,
		"star":                      h.star,
		"unstar":                    h.unstar,
		"getStarred2":               h.getStarred2,
		"getPlaylists":              h.getPlaylists,
		"getPlaylist":               h.getPlaylist,
		"createPlaylist":            h.createPlaylist,
		"updatePlaylist":            h.updatePlaylist,
		"deletePlaylist":            h.deletePlaylist,
	}
	return h
}

// ServeHTTP answers /rest/<endpoint> and /rest/<endpoint>.view, GET or POST
// (OpenSubsonic formPost).
func (h *SubsonicHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/rest/"), ".view")
	if err := r.ParseForm(); err != nil {
		h.writeError(w, r, subsonicError{subsonicErrGeneric, "invalid request"})
		return
	}

	endpoint, ok := h.endpoints[name]
	if !ok {
		h.writeError(w, r, errSubsonicNotFound("Endpoint "+name))
		return
	}
	user, err := h.authenticate(r)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	resp, err := endpoint(w, r, user)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	if resp != nil {
		h.write(w, r, resp)
	}
}

func (h *SubsonicHandler) authenticate(r *http.Request) (*model.User, error) {
	username := r.Form.Get("u")
	token, salt, password := r.Form.Get("t"), r.Form.Get("s"), r.Form.Get("p")
	if username == "" {
		return nil, errSubsonicMissing("u")
	}
	if token == "" && password == "" {
		return nil, errSubsonicMissing("t")
	}
	if token != "" && salt == "" {
		return nil, errSubsonicMissing("s")
	}
	user, err := h.auth.SubsonicUser(r.Context(), username, token, salt, password)
	switch {
	case errors.Is(err, service.ErrSubsonicBadCredentials):
		return nil, subsonicError{subsonicErrBadCredential, "Wrong username or password"}
	case errors.Is(err, service.ErrSubsonicNoPassword):
		// Code 41 makes clients that can fall back to sending the password
		// do so; that stores it for the token sign ins that follow.
		return nil, subsonicError{subsonicErrTokenAuth, "Token authentication is not ready for this account: sign in to Velox once (web or app), or use password authentication"}
	case err != nil:
		return nil, err
	}
	return user, nil
}

func (h *SubsonicHandler) newResponse() *subsonicResponse {
	return &subsonicResponse{
		Xmlns:         "http://subsonic.org/restapi",
		Status:        "ok",
		Version:       subsonicAPIVersion,
		Type:          "velox",
		ServerVersion: h.serverVersion,
		OpenSubsonic:  true,
	}
}

func (h *SubsonicHandler) writeError(w http.ResponseWriter, r *http.Request, err error) {
	var se subsonicError
	if !errors.As(err, &se) {
		slog.Error("subsonic request failed", "path", r.URL.Path, "error", err)
		se = subsonicError{subsonicErrGeneric, "Internal server error"}
	}
	resp := h.newResponse()
	resp.Status = "failed"
	resp.Error = &subsonicErrorBody{Code: se.code, Message: se.msg}
	h.write(w, r, resp)
}

// write sends resp as XML, or as JSON when the client asked with f=json.
// Errors too go out with status 200, as Subsonic clients expect.
func (h *SubsonicHandler) write(w http.ResponseWriter, r *http.Request, resp *subsonicResponse) {
	if f := r.Form.Get("f"); f == "json" || f == "jsonp" {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_ = json.NewEncoder(w).Encode(map[string]*subsonicResponse{"subsonic-response": resp})
		return
	}
	w.Header().Set("Content-Type", "application/xml; charset=utf-8")
	_, _ = w.Write([]byte(xml.Header))
	_ = xml.NewEncoder(w).Encode(resp)
}

// visible reports whether user may see the item, answering "not found" for
// one they may not, as the rest of the API does.
func (h *SubsonicHandler) visible(ctx context.Context, user *model.User, item repository.AccessItem, id int64, what string) error {
	ok, err := h.canSee(ctx, user.ID, item, id)
	if err != nil {
		return err
	}
	if !ok {
		return errSubsonicNotFound(what)
	}
	return nil
}

// formID reads a required numeric ID parameter.
func formID(r *http.Request, param string) (int64, error) {
	v := r.Form.Get(param)
	if v == "" {
		return 0, errSubsonicMissing(param)
	}
	id, err := strconv.ParseInt(v, 10, 64)
	if err != nil {
		return 0, errSubsonicNotFound("Item " + v)
	}
	return id, nil
}

// formIDs reads every value of a repeatable numeric ID parameter, skipping
// ones that aren't numbers.
func formIDs(r *http.Request, param string) []int64 {
	var ids []int64
	for _, v := range r.Form[param] {
		if id, err := strconv.ParseInt(v, 10, 64); err == nil {
			ids = append(ids, id)
		}
	}
	return ids
}

// formInt reads an optional number, fallback when absent or invalid.
func formInt(r *http.Request, param string, fallback int) int {
	if n, err := strconv.Atoi(r.Form.Get(param)); err == nil && n >= 0 {
		return n
	}
	return fallback
}

func (h *SubsonicHandler) ping(http.ResponseWriter, *http.Request, *model.User) (*subsonicResponse, error) {
	return h.newResponse(), nil
}

func (h *SubsonicHandler) getLicense(http.ResponseWriter, *http.Request, *model.User) (*subsonicResponse, error) {
	resp := h.newResponse()
	resp.License = &subsonicLicense{Valid: true}
	return resp, nil
}

func (h *SubsonicHandler) getOpenSubsonicExtensions(http.ResponseWriter, *http.Request, *model.User) (*subsonicResponse, error) {
	resp := h.newResponse()
	resp.OpenSubsonicExtensions = []subsonicExtension{
		{Name: "formPost", Versions: []int{1}},
		{Name: "songLyrics", Versions: []int{1}},
	}
	return resp, nil
}

func (h *SubsonicHandler) getUser(_ http.ResponseWriter, r *http.Request, user *model.User) (*subsonicResponse, error) {
	if name := r.Form.Get("username"); name != "" && !strings.EqualFold(name, user.Username) {
		return nil, subsonicError{50, "Only your own user can be read"}
	}
	libs, err := h.musicLibraries(r.Context(), user)
	if err != nil {
		return nil, err
	}
	folders := make([]int64, 0, len(libs))
	for _, l := range libs {
		folders = append(folders, l.ID)
	}
	resp := h.newResponse()
	resp.User = &subsonicUser{
		Username: user.Username, AdminRole: user.IsAdmin, ScrobblingEnabled: true,
		StreamRole: true, DownloadRole: true, PlaylistRole: true, CoverArtRole: true,
		Folder: folders,
	}
	return resp, nil
}

func (h *SubsonicHandler) getMusicFolders(_ http.ResponseWriter, r *http.Request, user *model.User) (*subsonicResponse, error) {
	libs, err := h.musicLibraries(r.Context(), user)
	if err != nil {
		return nil, err
	}
	folders := make([]subsonicMusicFolder, 0, len(libs))
	for _, l := range libs {
		folders = append(folders, subsonicMusicFolder{ID: l.ID, Name: l.Name})
	}
	resp := h.newResponse()
	resp.MusicFolders = &subsonicMusicFolders{MusicFolder: folders}
	return resp, nil
}

// musicLibraries returns the music libraries (Subsonic music folders) the
// user may see.
func (h *SubsonicHandler) musicLibraries(ctx context.Context, user *model.User) ([]model.Library, error) {
	libs, err := h.libraries.ListVisible(ctx, user.ID)
	if err != nil {
		return nil, err
	}
	music := make([]model.Library, 0, len(libs))
	for _, l := range libs {
		if l.Type == model.LibraryTypeMusic {
			music = append(music, l)
		}
	}
	return music, nil
}
