package service

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/oh-my-oops/velox/internal/model"
	"github.com/oh-my-oops/velox/pkg/translate"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fakeAIConfig points the translator at a local OpenAI-compatible stub that
// answers every request with a translation of validSRT's two cues, so these
// tests never reach a real provider.
func fakeAIConfig(t *testing.T) translate.AIConfig {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"{\"translations\":[\"Xin chào\",\"Dòng thứ hai\"]}"}}]}`))
	}))
	t.Cleanup(srv.Close)
	return translate.AIConfig{
		Provider: translate.ProviderOpenAICompatible,
		APIKey:   "test-key",
		BaseURL:  srv.URL,
		Model:    "test-model",
	}
}

func TestTranslate_HidesOtherUsersPrivateUpload(t *testing.T) {
	svc, _ := setupUploadTestService(t)
	ctx := context.Background()

	sub, err := svc.UploadSubtitle(ctx, uploadTestMedia, uploadTestAlice, srtUpload("a.srt"))
	require.NoError(t, err)

	// Not-found, as ServeContent does: translating would hand Bob a readable
	// copy of a subtitle he is not even allowed to know exists.
	_, err = svc.Translate(ctx, sub.ID, uploadTestBob, "en")
	assert.ErrorIs(t, err, ErrNotFound)
}

// A translation must be visible to exactly the users who can see its source.
// Before uploads existed every translation was public, which is still right for
// system subtitles but would publish a private upload to everyone.
func TestTranslateSubtitle_InheritsSourceOwnership(t *testing.T) {
	alice := uploadTestAlice

	tests := []struct {
		name        string
		owner       *int64
		shared      bool
		wantBobSees bool
	}{
		{name: "system subtitle stays public", owner: nil, wantBobSees: true},
		{name: "private upload stays private to its owner", owner: &alice, wantBobSees: false},
		{name: "shared upload stays shared", owner: &alice, shared: true, wantBobSees: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, cacheDir := setupUploadTestService(t)
			ctx := context.Background()

			path := filepath.Join(t.TempDir(), "source.vi.srt")
			require.NoError(t, os.WriteFile(path, []byte(validSRT), 0o644))
			source := &model.Subtitle{
				MediaFileID: 500, Language: "vi", Codec: "subrip", StreamIndex: -1,
				FilePath: path, UploadedBy: tt.owner, IsShared: tt.shared,
			}
			require.NoError(t, svc.Create(ctx, source))

			translated, err := svc.TranslateSubtitle(ctx, source.ID, "en", fakeAIConfig(t), "", cacheDir)
			require.NoError(t, err)

			assert.Equal(t, tt.owner, translated.UploadedBy)
			assert.Equal(t, tt.shared, translated.IsShared)

			// Check what was stored, not just what was returned: the list query is
			// what WatchPage renders.
			bobView, err := svc.ListByMediaFile(ctx, 500, uploadTestBob)
			require.NoError(t, err)
			bobSees := false
			for _, s := range bobView {
				if s.ID == translated.ID {
					bobSees = true
				}
			}
			assert.Equal(t, tt.wantBobSees, bobSees)
		})
	}
}
