package handler

import (
	"context"
	"errors"
	"net/http"
	"sort"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/oh-my-oops/velox/internal/model"
	"github.com/oh-my-oops/velox/internal/repository"
	"github.com/oh-my-oops/velox/internal/service"
)

// subsonicIgnoredArticles are left out when sorting artists into indexes.
const subsonicIgnoredArticles = "The El La Los Las Le Les"

func (h *SubsonicHandler) starred(ctx context.Context, user *model.User, itemType string, ids []int64) (map[int64]time.Time, error) {
	return h.music.StarredAt(ctx, user.ID, itemType, ids)
}

func (h *SubsonicHandler) toArtists(ctx context.Context, user *model.User, artists []model.MusicArtist) ([]subsonicArtist, error) {
	ids := make([]int64, len(artists))
	for i, a := range artists {
		ids[i] = a.ID
	}
	starred, err := h.starred(ctx, user, repository.FavoriteArtist, ids)
	if err != nil {
		return nil, err
	}
	out := make([]subsonicArtist, len(artists))
	for i, a := range artists {
		out[i] = toSubsonicArtist(a, starred)
	}
	return out, nil
}

func (h *SubsonicHandler) toAlbums(ctx context.Context, user *model.User, albums []model.MusicAlbum) ([]subsonicAlbum, error) {
	ids := make([]int64, len(albums))
	for i, a := range albums {
		ids[i] = a.ID
	}
	starred, err := h.starred(ctx, user, repository.FavoriteAlbum, ids)
	if err != nil {
		return nil, err
	}
	out := make([]subsonicAlbum, len(albums))
	for i, a := range albums {
		out[i] = toSubsonicAlbum(a, starred)
	}
	return out, nil
}

func (h *SubsonicHandler) toSongs(ctx context.Context, user *model.User, tracks []model.MusicTrack) ([]subsonicSong, error) {
	ids := make([]int64, len(tracks))
	for i, t := range tracks {
		ids[i] = t.ID
	}
	starred, err := h.starred(ctx, user, repository.FavoriteTrack, ids)
	if err != nil {
		return nil, err
	}
	out := make([]subsonicSong, len(tracks))
	for i, t := range tracks {
		out[i] = toSubsonicSong(t, starred)
	}
	return out, nil
}

// indexName is the index an artist is listed under: the first letter of its
// name without a leading article, "#" for anything else.
func indexName(name string) string {
	for _, article := range strings.Fields(subsonicIgnoredArticles) {
		if rest, ok := strings.CutPrefix(name, article+" "); ok {
			name = rest
			break
		}
	}
	if r, _ := utf8.DecodeRuneInString(name); unicode.IsLetter(r) {
		return strings.ToUpper(string(r))
	}
	return "#"
}

func (h *SubsonicHandler) getArtists(_ http.ResponseWriter, r *http.Request, user *model.User) (*subsonicResponse, error) {
	f := repository.MusicArtistFilter{
		AccessUserID: user.ID,
		LibraryID:    int64(formInt(r, "musicFolderId", 0)),
		Limit:        service.MaxMusicPageSize,
	}
	var all []model.MusicArtist
	for {
		page, _, err := h.music.ListArtists(r.Context(), f)
		if err != nil {
			return nil, err
		}
		all = append(all, page...)
		if len(page) < f.Limit {
			break
		}
		f.Offset += f.Limit
	}
	artists, err := h.toArtists(r.Context(), user, all)
	if err != nil {
		return nil, err
	}

	byIndex := map[string][]subsonicArtist{}
	var names []string
	for _, a := range artists {
		name := indexName(a.Name)
		if _, ok := byIndex[name]; !ok {
			names = append(names, name)
		}
		byIndex[name] = append(byIndex[name], a)
	}
	sort.Strings(names)
	indexes := make([]subsonicIndex, 0, len(names))
	for _, name := range names {
		indexes = append(indexes, subsonicIndex{Name: name, Artist: byIndex[name]})
	}

	resp := h.newResponse()
	resp.Artists = &subsonicArtists{IgnoredArticles: subsonicIgnoredArticles, Index: indexes}
	return resp, nil
}

func (h *SubsonicHandler) getArtist(_ http.ResponseWriter, r *http.Request, user *model.User) (*subsonicResponse, error) {
	id, err := formID(r, "id")
	if err != nil {
		return nil, err
	}
	if err = h.visible(r.Context(), user, repository.AccessMusicArtist, id, "Artist"); err != nil {
		return nil, err
	}
	detail, err := h.music.GetArtist(r.Context(), id)
	if errors.Is(err, service.ErrNotFound) {
		return nil, errSubsonicNotFound("Artist")
	}
	if err != nil {
		return nil, err
	}
	artists, err := h.toArtists(r.Context(), user, []model.MusicArtist{detail.MusicArtist})
	if err != nil {
		return nil, err
	}
	artist := artists[0]
	if artist.Album, err = h.toAlbums(r.Context(), user, append(detail.Albums, detail.AppearsOn...)); err != nil {
		return nil, err
	}
	artist.AlbumCount = len(artist.Album)
	resp := h.newResponse()
	resp.Artist = &artist
	return resp, nil
}

func (h *SubsonicHandler) getAlbum(_ http.ResponseWriter, r *http.Request, user *model.User) (*subsonicResponse, error) {
	id, err := formID(r, "id")
	if err != nil {
		return nil, err
	}
	if err = h.visible(r.Context(), user, repository.AccessMusicAlbum, id, "Album"); err != nil {
		return nil, err
	}
	detail, err := h.music.GetAlbum(r.Context(), id, user.ID)
	if errors.Is(err, service.ErrNotFound) {
		return nil, errSubsonicNotFound("Album")
	}
	if err != nil {
		return nil, err
	}
	albums, err := h.toAlbums(r.Context(), user, []model.MusicAlbum{detail.MusicAlbum})
	if err != nil {
		return nil, err
	}
	album := albums[0]
	if album.Song, err = h.toSongs(r.Context(), user, detail.Tracks); err != nil {
		return nil, err
	}
	resp := h.newResponse()
	resp.Album = &album
	return resp, nil
}

func (h *SubsonicHandler) getSong(_ http.ResponseWriter, r *http.Request, user *model.User) (*subsonicResponse, error) {
	id, err := formID(r, "id")
	if err != nil {
		return nil, err
	}
	if err = h.visible(r.Context(), user, repository.AccessMusicTrack, id, "Song"); err != nil {
		return nil, err
	}
	track, err := h.music.GetTrack(r.Context(), id)
	if errors.Is(err, service.ErrNotFound) {
		return nil, errSubsonicNotFound("Song")
	}
	if err != nil {
		return nil, err
	}
	songs, err := h.toSongs(r.Context(), user, []model.MusicTrack{*track})
	if err != nil {
		return nil, err
	}
	resp := h.newResponse()
	resp.Song = &songs[0]
	return resp, nil
}

func (h *SubsonicHandler) getGenres(_ http.ResponseWriter, r *http.Request, user *model.User) (*subsonicResponse, error) {
	genres, err := h.music.Genres(r.Context(), user.ID)
	if err != nil {
		return nil, err
	}
	out := make([]subsonicGenre, len(genres))
	for i, g := range genres {
		out[i] = subsonicGenre{Value: g.Name, SongCount: g.TrackCount, AlbumCount: g.AlbumCount}
	}
	resp := h.newResponse()
	resp.Genres = &subsonicGenres{Genre: out}
	return resp, nil
}

func (h *SubsonicHandler) getAlbumList2(_ http.ResponseWriter, r *http.Request, user *model.User) (*subsonicResponse, error) {
	f := repository.MusicAlbumFilter{
		AccessUserID: user.ID,
		LibraryID:    int64(formInt(r, "musicFolderId", 0)),
		Limit:        formInt(r, "size", 10),
		Offset:       formInt(r, "offset", 0),
	}
	listType := r.Form.Get("type")
	switch listType {
	case "random":
		f.Sort = "random"
	case "newest":
		f.Sort = "added"
	case "alphabeticalByName":
		f.Sort = "title"
	case "alphabeticalByArtist":
		f.Sort = "artist"
	case "byYear":
		if r.Form.Get("fromYear") == "" || r.Form.Get("toYear") == "" {
			return nil, errSubsonicMissing("fromYear/toYear")
		}
		f.FromYear, f.ToYear = formInt(r, "fromYear", 0), formInt(r, "toYear", 0)
		f.Sort = "year_asc"
		if f.FromYear > f.ToYear {
			f.Sort = "year"
		}
	case "byGenre":
		if f.Genre = r.Form.Get("genre"); f.Genre == "" {
			return nil, errSubsonicMissing("genre")
		}
	case "starred":
		f.StarredBy = user.ID
	case "recent":
		f.PlayedBy, f.Sort = user.ID, "recent"
	case "frequent":
		f.PlayedBy, f.Sort = user.ID, "most_played"
	case "highest":
		// Velox has no ratings.
		resp := h.newResponse()
		resp.AlbumList2 = &subsonicAlbumList{Album: []subsonicAlbum{}}
		return resp, nil
	case "":
		return nil, errSubsonicMissing("type")
	default:
		return nil, subsonicError{subsonicErrGeneric, "Unknown list type: " + listType}
	}

	albums, _, err := h.music.ListAlbums(r.Context(), f)
	if err != nil {
		return nil, err
	}
	out, err := h.toAlbums(r.Context(), user, albums)
	if err != nil {
		return nil, err
	}
	resp := h.newResponse()
	resp.AlbumList2 = &subsonicAlbumList{Album: out}
	return resp, nil
}

func (h *SubsonicHandler) listSongs(r *http.Request, user *model.User, f repository.MusicTrackFilter) ([]subsonicSong, error) {
	f.AccessUserID = user.ID
	f.LibraryID = int64(formInt(r, "musicFolderId", 0))
	tracks, _, err := h.music.ListTracks(r.Context(), f)
	if err != nil {
		return nil, err
	}
	return h.toSongs(r.Context(), user, tracks)
}

func (h *SubsonicHandler) getRandomSongs(_ http.ResponseWriter, r *http.Request, user *model.User) (*subsonicResponse, error) {
	songs, err := h.listSongs(r, user, repository.MusicTrackFilter{
		Genre:    r.Form.Get("genre"),
		FromYear: formInt(r, "fromYear", 0),
		ToYear:   formInt(r, "toYear", 0),
		Sort:     "random",
		Limit:    formInt(r, "size", 10),
	})
	if err != nil {
		return nil, err
	}
	resp := h.newResponse()
	resp.RandomSongs = &subsonicSongs{Song: songs}
	return resp, nil
}

func (h *SubsonicHandler) getSongsByGenre(_ http.ResponseWriter, r *http.Request, user *model.User) (*subsonicResponse, error) {
	genre := r.Form.Get("genre")
	if genre == "" {
		return nil, errSubsonicMissing("genre")
	}
	songs, err := h.listSongs(r, user, repository.MusicTrackFilter{
		Genre:  genre,
		Sort:   "artist",
		Limit:  formInt(r, "count", 10),
		Offset: formInt(r, "offset", 0),
	})
	if err != nil {
		return nil, err
	}
	resp := h.newResponse()
	resp.SongsByGenre = &subsonicSongs{Song: songs}
	return resp, nil
}

// getSimilarSongs2 makes a radio from an artist. Velox has no similarity
// data, so it takes the artist's songs, then songs of the same genre, then
// any songs, each in random order, up to count.
func (h *SubsonicHandler) getSimilarSongs2(_ http.ResponseWriter, r *http.Request, user *model.User) (*subsonicResponse, error) {
	id, err := formID(r, "id")
	if err != nil {
		return nil, err
	}
	if err = h.visible(r.Context(), user, repository.AccessMusicArtist, id, "Artist"); err != nil {
		return nil, err
	}
	count := min(formInt(r, "count", 50), service.MaxMusicPageSize)

	var tracks []model.MusicTrack
	seen := map[int64]bool{}
	add := func(f repository.MusicTrackFilter) error {
		f.AccessUserID, f.Sort, f.Limit = user.ID, "random", count
		page, _, listErr := h.music.ListTracks(r.Context(), f)
		if listErr != nil {
			return listErr
		}
		for _, t := range page {
			if len(tracks) < count && !seen[t.ID] {
				seen[t.ID] = true
				tracks = append(tracks, t)
			}
		}
		return nil
	}
	if err = add(repository.MusicTrackFilter{ArtistID: id}); err != nil {
		return nil, err
	}
	if len(tracks) > 0 && tracks[0].Genre != "" && len(tracks) < count {
		if err = add(repository.MusicTrackFilter{Genre: tracks[0].Genre}); err != nil {
			return nil, err
		}
	}
	if len(tracks) < count {
		if err = add(repository.MusicTrackFilter{}); err != nil {
			return nil, err
		}
	}

	songs, err := h.toSongs(r.Context(), user, tracks)
	if err != nil {
		return nil, err
	}
	resp := h.newResponse()
	resp.SimilarSongs2 = &subsonicSongs{Song: songs}
	return resp, nil
}

// search3 matches artists, albums and songs by name. An empty query matches
// everything, which clients use to copy the whole library page by page.
func (h *SubsonicHandler) search3(_ http.ResponseWriter, r *http.Request, user *model.User) (*subsonicResponse, error) {
	ctx := r.Context()
	query := strings.Trim(strings.TrimSpace(r.Form.Get("query")), `"`)
	folder := int64(formInt(r, "musicFolderId", 0))
	result := &subsonicSearchResult{Artist: []subsonicArtist{}, Album: []subsonicAlbum{}, Song: []subsonicSong{}}

	if n := formInt(r, "artistCount", 20); n > 0 {
		artists, _, err := h.music.ListArtists(ctx, repository.MusicArtistFilter{
			AccessUserID: user.ID, LibraryID: folder, Search: query, Limit: n, Offset: formInt(r, "artistOffset", 0),
		})
		if err != nil {
			return nil, err
		}
		if result.Artist, err = h.toArtists(ctx, user, artists); err != nil {
			return nil, err
		}
	}
	if n := formInt(r, "albumCount", 20); n > 0 {
		albums, _, err := h.music.ListAlbums(ctx, repository.MusicAlbumFilter{
			AccessUserID: user.ID, LibraryID: folder, Search: query, Limit: n, Offset: formInt(r, "albumOffset", 0),
		})
		if err != nil {
			return nil, err
		}
		if result.Album, err = h.toAlbums(ctx, user, albums); err != nil {
			return nil, err
		}
	}
	if n := formInt(r, "songCount", 20); n > 0 {
		tracks, _, err := h.music.ListTracks(ctx, repository.MusicTrackFilter{
			AccessUserID: user.ID, LibraryID: folder, Search: query, Limit: n, Offset: formInt(r, "songOffset", 0),
		})
		if err != nil {
			return nil, err
		}
		if result.Song, err = h.toSongs(ctx, user, tracks); err != nil {
			return nil, err
		}
	}

	resp := h.newResponse()
	resp.SearchResult3 = result
	return resp, nil
}
