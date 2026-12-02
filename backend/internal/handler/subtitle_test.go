package handler

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/oh-my-oops/velox/internal/apperror"
	"github.com/oh-my-oops/velox/internal/apperror/subtitleerr"
	"github.com/oh-my-oops/velox/internal/auth"
	"github.com/oh-my-oops/velox/internal/database"
	"github.com/oh-my-oops/velox/internal/repository"
	"github.com/oh-my-oops/velox/internal/service"
)

// playbackFixture is a migrated database holding a user, a movie with a primary
// file that carries a system subtitle (whose file is gone) and an audio track,
// and a movie without files.
type playbackFixture struct {
	db                    *sql.DB
	user                  int64
	movie, file, fileless int64
	subtitle, track       int64
}

func newPlaybackFixture(t *testing.T) playbackFixture {
	t.Helper()
	db, err := database.Open(filepath.Join(t.TempDir(), "velox.db"))
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	require.NoError(t, database.Migrate(db))

	f := playbackFixture{db: db}
	f.user = f.insert(t, `INSERT INTO users (username, display_name, password_hash) VALUES ('viewer', 'Viewer', 'x')`)
	lib := f.insert(t, `INSERT INTO libraries (name, path, type) VALUES ('Movies', '/movies', 'movies')`)
	f.movie = f.insert(t, `INSERT INTO media (library_id, media_type, title, sort_title) VALUES (?, 'movie', 'Movie', 'Movie')`, lib)
	f.file = f.insert(t, `INSERT INTO media_files (media_id, file_path, is_primary, duration) VALUES (?, '/movies/movie.mkv', 1, 60)`, f.movie)
	f.fileless = f.insert(t, `INSERT INTO media (library_id, media_type, title, sort_title) VALUES (?, 'movie', 'No Files', 'No Files')`, lib)
	f.subtitle = f.insert(t, `INSERT INTO subtitles (media_file_id, language, codec, is_embedded, stream_index, file_path)
		VALUES (?, 'vi', 'subrip', 0, -1, '/movies/missing.vi.srt')`, f.file)
	f.track = f.insert(t, `INSERT INTO audio_tracks (media_file_id, stream_index, codec, language) VALUES (?, 1, 'aac', 'en')`, f.file)
	return f
}

func (f playbackFixture) insert(t *testing.T, query string, args ...any) int64 {
	t.Helper()
	res, err := f.db.Exec(query, args...)
	require.NoError(t, err)
	id, err := res.LastInsertId()
	require.NoError(t, err)
	return id
}

// playbackCase is one request a handler must answer with an error envelope.
type playbackCase struct {
	name   string
	serve  http.HandlerFunc
	target string            // URL with its query; "/" when empty
	path   map[string]string // path values
	body   string
	user   int64 // signed-in user; 0 for none
	admin  bool
	status int
	code   string
	field  string // the errorTrace field of a validation error
}

func runPlaybackCases(t *testing.T, cases []playbackCase) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			target := tc.target
			if target == "" {
				target = "/"
			}
			req := httptest.NewRequest(http.MethodPost, target, strings.NewReader(tc.body))
			for k, v := range tc.path {
				req.SetPathValue(k, v)
			}
			if tc.user > 0 {
				req = req.WithContext(auth.ContextWithUser(req.Context(), tc.user, tc.admin))
			}
			w := httptest.NewRecorder()
			tc.serve(w, req)
			assertPlaybackErr(t, w, tc.status, tc.code, tc.field)
		})
	}
}

// assertPlaybackErr checks the HTTP status and the envelope's statusCode,
// errorCode and, when field is set, the field its errorTrace names.
func assertPlaybackErr(t *testing.T, w *httptest.ResponseRecorder, status int, code, field string) {
	t.Helper()
	var body struct {
		ErrorCode  string                `json:"errorCode"`
		StatusCode int                   `json:"statusCode"`
		ErrorTrace []apperror.FieldError `json:"errorTrace"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body), w.Body.String())
	assert.Equal(t, status, w.Code, w.Body.String())
	assert.Equal(t, status, body.StatusCode)
	assert.Equal(t, code, body.ErrorCode)
	if field != "" && assert.Len(t, body.ErrorTrace, 1) {
		assert.Equal(t, field, body.ErrorTrace[0].Field)
	}
}

func TestSubtitleHandlerErrors(t *testing.T) {
	f := newPlaybackFixture(t)
	svc := service.NewSubtitleService(f.db, repository.NewSubtitleRepo(f.db), repository.NewMediaFileRepo(f.db), repository.NewMediaRepo(f.db), nil)
	h := NewSubtitleHandler(svc)
	const validation = apperror.CodeValidation

	runPlaybackCases(t, []playbackCase{
		{name: "list: bad media file id", serve: h.ListByMediaFile, path: map[string]string{"media_file_id": "x"}, status: 400, code: validation, field: "media_file_id"},
		{name: "list: not signed in", serve: h.ListByMediaFile, path: map[string]string{"media_file_id": fmt.Sprint(f.file)}, status: 401, code: "AUTH:10003"},
		{name: "get: bad id", serve: h.Get, path: map[string]string{"id": "x"}, status: 400, code: validation, field: "id"},
		{name: "get: missing", serve: h.Get, path: map[string]string{"id": "999"}, status: 404, code: "SUBTITLE:10001"},
		{name: "create: bad body", serve: h.Create, body: "{", status: 400, code: validation, field: "body"},
		{name: "update: bad id", serve: h.Update, path: map[string]string{"id": "x"}, status: 400, code: validation, field: "id"},
		{name: "update: missing", serve: h.Update, path: map[string]string{"id": "999"}, body: "{}", status: 404, code: "SUBTITLE:10001"},
		{name: "update: bad body", serve: h.Update, path: map[string]string{"id": fmt.Sprint(f.subtitle)}, body: "{", status: 400, code: validation, field: "body"},
		{name: "delete: bad id", serve: h.Delete, path: map[string]string{"id": "x"}, status: 400, code: validation, field: "id"},
		{name: "delete: not signed in", serve: h.Delete, path: map[string]string{"id": fmt.Sprint(f.subtitle)}, status: 401, code: "AUTH:10003"},
		{name: "delete: missing", serve: h.Delete, path: map[string]string{"id": "999"}, user: f.user, status: 404, code: "SUBTITLE:10001"},
		{name: "delete: system subtitle by a user", serve: h.Delete, path: map[string]string{"id": fmt.Sprint(f.subtitle)}, user: f.user, status: 403, code: "SUBTITLE:10002"},
		{name: "serve: bad id", serve: h.Serve, path: map[string]string{"subtitle_id": "x"}, status: 400, code: validation, field: "subtitle_id"},
		{name: "serve: not signed in", serve: h.Serve, path: map[string]string{"subtitle_id": fmt.Sprint(f.subtitle)}, status: 401, code: "AUTH:10003"},
		{name: "serve: file gone", serve: h.Serve, path: map[string]string{"subtitle_id": fmt.Sprint(f.subtitle)}, user: f.user, status: 404, code: "SUBTITLE:10003"},
		{name: "set default: bad media file id", serve: h.SetDefault, path: map[string]string{"media_file_id": "x", "subtitle_id": "1"}, status: 400, code: validation, field: "media_file_id"},
		{name: "set default: bad subtitle id", serve: h.SetDefault, path: map[string]string{"media_file_id": fmt.Sprint(f.file), "subtitle_id": "x"}, status: 400, code: validation, field: "subtitle_id"},
		{name: "set default: missing", serve: h.SetDefault, path: map[string]string{"media_file_id": fmt.Sprint(f.file), "subtitle_id": "999"}, status: 404, code: "SUBTITLE:10001"},
		{name: "translate: bad id", serve: h.Translate, path: map[string]string{"id": "x"}, status: 400, code: validation, field: "id"},
		{name: "translate: bad body", serve: h.Translate, path: map[string]string{"id": fmt.Sprint(f.subtitle)}, body: "{", status: 400, code: validation, field: "body"},
		{name: "translate: no target", serve: h.Translate, path: map[string]string{"id": fmt.Sprint(f.subtitle)}, body: "{}", status: 400, code: validation, field: "target_language"},
		{name: "translate: not signed in", serve: h.Translate, path: map[string]string{"id": fmt.Sprint(f.subtitle)}, body: `{"target_language":"en"}`, status: 401, code: "AUTH:10003"},
		{name: "translate: missing", serve: h.Translate, path: map[string]string{"id": "999"}, body: `{"target_language":"en"}`, user: f.user, status: 404, code: "SUBTITLE:10001"},
		{name: "translate: already that language", serve: h.Translate, path: map[string]string{"id": fmt.Sprint(f.subtitle)}, body: `{"target_language":"vi"}`, user: f.user, status: 500, code: "SUBTITLE:10011"},
	})
}

func TestAudioTrackHandlerErrors(t *testing.T) {
	f := newPlaybackFixture(t)
	h := NewAudioTrackHandler(service.NewAudioTrackService(f.db, repository.NewAudioTrackRepo(f.db)))
	const validation = apperror.CodeValidation

	runPlaybackCases(t, []playbackCase{
		{name: "list: bad media file id", serve: h.ListByMediaFile, path: map[string]string{"media_file_id": "x"}, status: 400, code: validation, field: "media_file_id"},
		{name: "get: bad id", serve: h.Get, path: map[string]string{"id": "x"}, status: 400, code: validation, field: "id"},
		{name: "get: missing", serve: h.Get, path: map[string]string{"id": "999"}, status: 404, code: "AUDIO_TRACK:10001"},
		{name: "create: bad body", serve: h.Create, body: "{", status: 400, code: validation, field: "body"},
		{name: "update: bad id", serve: h.Update, path: map[string]string{"id": "x"}, status: 400, code: validation, field: "id"},
		{name: "update: missing", serve: h.Update, path: map[string]string{"id": "999"}, body: "{}", status: 404, code: "AUDIO_TRACK:10001"},
		{name: "update: bad body", serve: h.Update, path: map[string]string{"id": fmt.Sprint(f.track)}, body: "{", status: 400, code: validation, field: "body"},
		{name: "delete: bad id", serve: h.Delete, path: map[string]string{"id": "x"}, status: 400, code: validation, field: "id"},
		{name: "delete: missing", serve: h.Delete, path: map[string]string{"id": "999"}, status: 404, code: "AUDIO_TRACK:10001"},
		{name: "set default: bad media file id", serve: h.SetDefault, path: map[string]string{"media_file_id": "x", "track_id": "1"}, status: 400, code: validation, field: "media_file_id"},
		{name: "set default: bad track id", serve: h.SetDefault, path: map[string]string{"media_file_id": fmt.Sprint(f.file), "track_id": "x"}, status: 400, code: validation, field: "track_id"},
		{name: "set default: missing", serve: h.SetDefault, path: map[string]string{"media_file_id": fmt.Sprint(f.file), "track_id": "999"}, status: 404, code: "AUDIO_TRACK:10001"},
	})
}

// subtitleUploadBody is a multipart form with a file field (when filename is
// set) and a language field (when language is set).
func subtitleUploadBody(t *testing.T, filename string, data []byte, language string) (*bytes.Buffer, string) {
	t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	if filename != "" {
		fw, err := mw.CreateFormFile("file", filename)
		require.NoError(t, err)
		_, err = fw.Write(data)
		require.NoError(t, err)
	}
	if language != "" {
		require.NoError(t, mw.WriteField("language", language))
	}
	require.NoError(t, mw.Close())
	return &buf, mw.FormDataContentType()
}

func TestSubtitleUploadErrors(t *testing.T) {
	f := newPlaybackFixture(t)
	svc := service.NewSubtitleService(f.db, repository.NewSubtitleRepo(f.db), repository.NewMediaFileRepo(f.db), repository.NewMediaRepo(f.db), nil)
	svc.SetCacheDir(t.TempDir())
	h := NewSubtitleHandler(svc)

	// The user already uploaded the most allowed for the movie's file.
	for i := range service.MaxSubtitleUploadsPerUser {
		f.insert(t, `INSERT INTO subtitles (media_file_id, language, codec, is_embedded, stream_index, file_path, uploaded_by)
			VALUES (?, 'vi', 'subrip', 0, -1, ?, ?)`, f.file, fmt.Sprintf("/uploads/%d.srt", i), f.user)
	}

	srt := []byte("1\n00:00:01,000 --> 00:00:04,000\nHello there\n")
	// 0x81 and 0x8D are unmapped in Windows-1252 and Windows-1258.
	undecodable := append([]byte("1\n00:00:01,000 --> 00:00:04,000\n"), 0x81, 0x8D, 0x8F, 0x90, 0x9D)

	tests := []struct {
		name     string
		user     int64
		media    string
		filename string
		data     []byte
		language string
		status   int
		code     string
		field    string
	}{
		{name: "not signed in", media: fmt.Sprint(f.movie), filename: "a.srt", data: srt, language: "vi", status: 401, code: "AUTH:10003"},
		{name: "bad media id", user: f.user, media: "x", filename: "a.srt", data: srt, language: "vi", status: 400, code: apperror.CodeValidation, field: "id"},
		{name: "too large", user: f.user, media: fmt.Sprint(f.movie), filename: "a.srt", data: make([]byte, service.MaxSubtitleUploadBytes+1), language: "vi", status: 413, code: "SUBTITLE:10004"},
		{name: "no file field", user: f.user, media: fmt.Sprint(f.movie), language: "vi", status: 400, code: apperror.CodeValidation, field: "file"},
		{name: "no language", user: f.user, media: fmt.Sprint(f.movie), filename: "a.srt", data: srt, status: 400, code: apperror.CodeValidation, field: "language"},
		{name: "unsupported extension", user: f.user, media: fmt.Sprint(f.movie), filename: "a.ass", data: srt, language: "vi", status: 400, code: "SUBTITLE:10005"},
		{name: "not a subtitle", user: f.user, media: fmt.Sprint(f.movie), filename: "a.srt", data: []byte("MZ\x90\x00binary"), language: "vi", status: 400, code: "SUBTITLE:10006"},
		{name: "unknown encoding", user: f.user, media: fmt.Sprint(f.movie), filename: "a.srt", data: undecodable, language: "vi", status: 400, code: "SUBTITLE:10007"},
		{name: "upload limit reached", user: f.user, media: fmt.Sprint(f.movie), filename: "a.srt", data: srt, language: "vi", status: 429, code: "SUBTITLE:10008"},
		{name: "media without a file", user: f.user, media: fmt.Sprint(f.fileless), filename: "a.srt", data: srt, language: "vi", status: 500, code: apperror.CodeInternal},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body, contentType := subtitleUploadBody(t, tt.filename, tt.data, tt.language)
			req := httptest.NewRequest(http.MethodPost, "/", body)
			req.Header.Set("Content-Type", contentType)
			req.SetPathValue("id", tt.media)
			if tt.user > 0 {
				req = req.WithContext(auth.ContextWithUser(req.Context(), tt.user, false))
			}
			w := httptest.NewRecorder()
			h.Upload(w, req)
			assertPlaybackErr(t, w, tt.status, tt.code, tt.field)
		})
	}
}

func TestSubtitleSearchHandlerErrors(t *testing.T) {
	f := newPlaybackFixture(t)
	svc := service.NewSubtitleSearchService(repository.NewMediaRepo(f.db), repository.NewMediaFileRepo(f.db), repository.NewSubtitleRepo(f.db),
		nil, nil, nil, nil, nil, t.TempDir())
	h := NewSubtitleSearchHandler(svc)
	const validation = apperror.CodeValidation
	movie := map[string]string{"id": fmt.Sprint(f.movie)}

	runPlaybackCases(t, []playbackCase{
		{name: "search: bad id", serve: h.Search, path: map[string]string{"id": "x"}, status: 400, code: validation, field: "id"},
		{name: "download: bad id", serve: h.Download, path: map[string]string{"id": "x"}, status: 400, code: validation, field: "id"},
		{name: "download: bad body", serve: h.Download, path: movie, body: "{", status: 400, code: validation, field: "body"},
		{name: "download: no provider", serve: h.Download, path: movie, body: `{"external_id":"1"}`, status: 400, code: validation, field: "provider"},
		{name: "download: no external id", serve: h.Download, path: movie, body: `{"provider":"podnapisi"}`, status: 400, code: validation, field: "external_id"},
		{name: "download: unknown provider", serve: h.Download, path: movie, body: `{"provider":"nope","external_id":"1"}`, status: 400, code: validation, field: "provider"},
		{name: "auto-download: not signed in", serve: h.AutoDownload, path: movie, status: 401, code: "AUTH:10003"},
		{name: "auto-download: bad id", serve: h.AutoDownload, path: map[string]string{"id": "x"}, user: f.user, status: 400, code: validation, field: "id"},
	})
}

// Auto-download needs the subtitle providers, so its mapping is tested alone.
func TestAutoDownloadError(t *testing.T) {
	providerFailed := fmt.Errorf("downloading from podnapisi: %w: %w", subtitleerr.DownloadFailed(), errors.New("bad status: 503"))

	tests := []struct {
		name   string
		err    error
		status int
		code   string
	}{
		{"nothing found", fmt.Errorf("no vi subtitles found for media 7: %w", subtitleerr.NoMatch()), 404, "SUBTITLE:10010"},
		{"best match failed to download", fmt.Errorf("downloading best subtitle: %w", providerFailed), 404, "SUBTITLE:10010"},
		{"anything else", errors.New("getting preferences: database is locked"), 500, apperror.CodeInternal},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := apperror.Map(autoDownloadError(tt.err))
			assert.Equal(t, tt.status, got.Status)
			assert.Equal(t, tt.code, got.ErrorCode)
		})
	}
}
