package handler

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/oh-my-oops/velox/internal/apperror"
	"github.com/oh-my-oops/velox/internal/playback"
	"github.com/oh-my-oops/velox/internal/repository"
	"github.com/oh-my-oops/velox/internal/service"
	"github.com/oh-my-oops/velox/internal/transcoder"
)

func TestBuildHLSRedirectURLPreservesAuthAndPlaybackQuery(t *testing.T) {
	original := url.Values{
		"api_key": {"stream-key"},
		"token":   {"abc123"},
		"at":      {"11"},
		"sub":     {"vi"},
		"start":   {"3480.5"},
		"ssid":    {"viewer123"},
	}

	got := buildHLSRedirectURL(323, 323, "viewer123", original)

	if !strings.HasPrefix(got, "/api/stream/323/hls/master.m3u8?") {
		t.Fatalf("unexpected redirect path: %s", got)
	}
	if !strings.Contains(got, "fid=323") {
		t.Fatalf("redirect missing fid: %s", got)
	}
	if !strings.Contains(got, "api_key=stream-key") {
		t.Fatalf("redirect missing api_key: %s", got)
	}
	if !strings.Contains(got, "token=abc123") {
		t.Fatalf("redirect missing token: %s", got)
	}
	if !strings.Contains(got, "at=11") {
		t.Fatalf("redirect missing audio track: %s", got)
	}
	if !strings.Contains(got, "start=3480.5") {
		t.Fatalf("redirect missing start offset: %s", got)
	}
	if !strings.Contains(got, "ssid=viewer123") {
		t.Fatalf("redirect missing stream session id: %s", got)
	}
	if strings.Contains(got, "sub=vi") {
		t.Fatalf("redirect should not carry subtitle language hint: %s", got)
	}
}

func TestRewriteHLSPlaylistPropagatesToken(t *testing.T) {
	content := []byte("#EXTM3U\n#EXT-X-STREAM-INF:BANDWIDTH=4000000\nf323_q1080.m3u8\n#EXT-X-MEDIA:TYPE=AUDIO,URI=\"audio_1.m3u8\"\nf323_seg_0001.ts\n")
	query := url.Values{
		"api_key": {"stream-key"},
		"token":   {"abc123"},
		"at":      {"11"},
		"si":      {"2"},
		"start":   {"120"},
		"ssid":    {"viewer123"},
	}

	got := string(rewriteHLSPlaylist(content, query))

	for _, want := range []string{
		"f323_q1080.m3u8?api_key=stream-key&at=11&si=2&ssid=viewer123&start=120&token=abc123",
		"URI=\"audio_1.m3u8?api_key=stream-key&at=11&si=2&ssid=viewer123&start=120&token=abc123\"",
		"f323_seg_0001.ts?api_key=stream-key&ssid=viewer123&token=abc123",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("rewritten playlist missing %q in %q", want, got)
		}
	}
}

func TestHLSABRMasterRejectsSessionScopedRequest(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/stream/42/hls/abr.m3u8?ssid=viewer123", nil)
	req.SetPathValue("id", "42")
	rr := httptest.NewRecorder()

	handler := &StreamHandler{}
	handler.HLSABRMaster(rr, req)

	assertPlaybackErr(t, rr, http.StatusConflict, "STREAM:10003", "")
}

func TestStreamHandlerErrors(t *testing.T) {
	f := newPlaybackFixture(t)
	tr := transcoder.New(t.TempDir(), "", 1, false)
	t.Cleanup(tr.Close)
	svc := service.NewStreamService(repository.NewMediaFileRepo(f.db), repository.NewAudioTrackRepo(f.db), tr)
	legacy := NewStreamHandler(svc, nil)
	v2 := NewStreamHandler(svc, transcoder.NewManager(t.TempDir(), "", false))
	const validation = apperror.CodeValidation
	movie := fmt.Sprint(f.movie)
	// v2 names a segment by session, media, file, subtitle, audio track, video
	// copy and height.
	v2Segment := func(mediaID, fileID int64, rest string) string {
		return fmt.Sprintf("v2_ssabc_%d_f%d_si-1_at0_vc0_h0_%s", mediaID, fileID, rest)
	}

	runPlaybackCases(t, []playbackCase{
		{name: "direct play: bad id", serve: legacy.DirectPlay, path: map[string]string{"id": "x"}, status: 400, code: validation, field: "id"},
		{name: "direct play: unknown file", serve: legacy.DirectPlay, target: "/?fid=999", path: map[string]string{"id": movie}, status: 404, code: "MEDIA:10001"},
		{name: "direct play: media without files", serve: legacy.DirectPlay, path: map[string]string{"id": fmt.Sprint(f.fileless)}, status: 404, code: "MEDIA:10001"},
		{name: "hls master: bad id", serve: v2.HLSMaster, path: map[string]string{"id": "x"}, status: 400, code: validation, field: "id"},
		{name: "hls master: no stream manager", serve: legacy.HLSMaster, path: map[string]string{"id": movie}, status: 500, code: apperror.CodeInternal},
		{name: "hls master: unknown file", serve: v2.HLSMaster, target: "/?fid=999", path: map[string]string{"id": movie}, status: 404, code: "MEDIA:10002"},
		{name: "abr: bad id", serve: legacy.HLSABRMaster, path: map[string]string{"id": "x"}, status: 400, code: validation, field: "id"},
		{name: "abr: media without files", serve: legacy.HLSABRMaster, path: map[string]string{"id": fmt.Sprint(f.fileless)}, status: 404, code: "MEDIA:10001"},
		{name: "segment: bad id", serve: legacy.HLSSegment, path: map[string]string{"id": "x", "segment": "seg_0001.ts"}, status: 400, code: validation, field: "id"},
		{name: "segment: bad name", serve: legacy.HLSSegment, path: map[string]string{"id": movie, "segment": "seg.txt"}, status: 400, code: validation, field: "segment"},
		{name: "segment: not transcoded", serve: legacy.HLSSegment, path: map[string]string{"id": movie, "segment": "seg_0001.ts"}, status: 404, code: "STREAM:10001"},
		{name: "v2 segment: other media", serve: v2.HLSSegment, path: map[string]string{"id": movie, "segment": v2Segment(f.fileless, f.file, "video_0.m4s")}, status: 404, code: "MEDIA:10002"},
		{name: "v2 segment: unknown file", serve: v2.HLSSegment, path: map[string]string{"id": movie, "segment": v2Segment(f.movie, 999, "video_0.m4s")}, status: 404, code: "MEDIA:10002"},
		{name: "v2 segment: numbered mp4", serve: v2.HLSSegment, path: map[string]string{"id": movie, "segment": v2Segment(f.movie, f.file, "video_5.mp4")}, status: 400, code: validation, field: "segment"},
		{name: "stop: bad id", serve: legacy.StopTranscode, path: map[string]string{"id": "x"}, status: 400, code: validation, field: "id"},
		{name: "stop session: bad id", serve: legacy.StopTranscodeBySession, path: map[string]string{"ssid": "!!"}, status: 400, code: validation, field: "ssid"},
	})
}

func TestParseStartOffset(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want float64
	}{
		{name: "empty", raw: "", want: 0},
		{name: "invalid", raw: "abc", want: 0},
		{name: "negative", raw: "-5", want: 0},
		{name: "valid", raw: "123.5", want: 123.5},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := parseStartOffset(tt.raw); got != tt.want {
				t.Fatalf("parseStartOffset(%q) = %v, want %v", tt.raw, got, tt.want)
			}
		})
	}
}

func TestExplicitPlaybackMethod(t *testing.T) {
	tests := []struct {
		raw  string
		want string
	}{
		{raw: "direct", want: string(playback.MethodDirectPlay)},
		{raw: "directstream", want: string(playback.MethodDirectStream)},
		{raw: "unknown", want: ""},
	}

	for _, tt := range tests {
		t.Run(tt.raw, func(t *testing.T) {
			if got := string(explicitPlaybackMethod(tt.raw)); got != tt.want {
				t.Fatalf("explicitPlaybackMethod(%q) = %q, want %q", tt.raw, got, tt.want)
			}
		})
	}
}
