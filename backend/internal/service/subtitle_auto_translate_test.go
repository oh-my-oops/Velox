package service

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/oh-my-oops/velox/internal/apperror/subtitleerr"
	"github.com/oh-my-oops/velox/internal/model"
	"github.com/oh-my-oops/velox/internal/repository"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// validASS holds the same two lines as validSRT, so fakeAIConfig's answer fits.
//
//nolint:misspell // "Dialogue" is the ASS event keyword.
const validASS = `[Script Info]
ScriptType: v4.00+

[V4+ Styles]
Format: Name, Fontname, Fontsize, PrimaryColour, SecondaryColour, OutlineColour, BackColour, Bold, Italic, Underline, StrikeOut, ScaleX, ScaleY, Spacing, Angle, BorderStyle, Outline, Shadow, Alignment, MarginL, MarginR, MarginV, Encoding
Style: Default,Arial,20,&H00FFFFFF,&H000000FF,&H00000000,&H00000000,0,0,0,0,100,100,0,0,1,2,0,2,10,10,10,1

[Events]
Format: Layer, Start, End, Style, Name, MarginL, MarginR, MarginV, Effect, Text
Dialogue: 0,0:00:01.00,0:00:04.00,Default,,0,0,0,,Hello there
Dialogue: 0,0:00:05.00,0:00:08.00,Default,,0,0,0,,Second line
`

func writeSubtitleFile(t *testing.T, name, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	require.NoError(t, os.WriteFile(path, []byte(content), 0o644))
	return path
}

// The translator parses SRT only; an ASS file used to fail with "no subtitle
// cues found". The scanner stores files it finds next to a video without a
// codec, so the extension has to tell.
func TestTranslateSubtitle_ConvertsASSToSRT(t *testing.T) {
	for _, codec := range []string{"ass", ""} {
		t.Run("codec "+codec, func(t *testing.T) {
			svc, cacheDir := setupUploadTestService(t)
			ctx := context.Background()

			source := &model.Subtitle{
				MediaFileID: 500, Language: "en", Codec: codec, StreamIndex: -1,
				FilePath: writeSubtitleFile(t, "movie.en.ass", validASS),
			}
			require.NoError(t, svc.Create(ctx, source))

			translated, err := svc.TranslateSubtitle(ctx, source.ID, "vi", fakeAIConfig(t), "", cacheDir)
			require.NoError(t, err)

			data, err := os.ReadFile(translated.FilePath)
			require.NoError(t, err)
			assert.Contains(t, string(data), "Xin chào")
			assert.Contains(t, string(data), "00:00:05,000 --> 00:00:08,000")
		})
	}
}

func TestTranslateSubtitle_RejectsImageBased(t *testing.T) {
	svc, cacheDir := setupUploadTestService(t)
	ctx := context.Background()

	source := &model.Subtitle{
		MediaFileID: 500, Language: "eng", Codec: "hdmv_pgs_subtitle", IsEmbedded: true, StreamIndex: 2,
	}
	require.NoError(t, svc.Create(ctx, source))

	_, err := svc.TranslateSubtitle(ctx, source.ID, "vi", fakeAIConfig(t), "", cacheDir)
	assert.ErrorIs(t, err, subtitleerr.ImageBased())
}

func TestAutoTranslateAll_PicksTextSourceAndNormalizesLanguages(t *testing.T) {
	tests := []struct {
		name string
		subs []model.Subtitle
		// wantNew is the number of subtitles the run adds.
		wantNew int
	}{
		{
			name: "skips the PGS track and translates the ASS file",
			subs: []model.Subtitle{
				{Language: "eng", Codec: "hdmv_pgs_subtitle", IsEmbedded: true, StreamIndex: 2},
				{Language: "en", Codec: "ass", StreamIndex: -1, FilePath: "ass"},
			},
			wantNew: 1,
		},
		{
			name: "only a PGS track: nothing to translate",
			subs: []model.Subtitle{
				{Language: "eng", Codec: "hdmv_pgs_subtitle", IsEmbedded: true, StreamIndex: 2},
			},
			wantNew: 0,
		},
		{
			name: "a vie track already counts as vi",
			subs: []model.Subtitle{
				{Language: "eng", Codec: "subrip", StreamIndex: -1, FilePath: "srt"},
				{Language: "vie", Codec: "subrip", StreamIndex: -1, FilePath: "srt"},
			},
			wantNew: 0,
		},
		{
			// Like subtitle 5526 on the NAS: a RAR archive downloaded as .srt.
			name: "a broken download is not used as the source",
			subs: []model.Subtitle{
				{Language: "en", Codec: "srt", StreamIndex: -1, FilePath: "rar"},
				{Language: "eng", Codec: "subrip", StreamIndex: -1, FilePath: "srt"},
			},
			wantNew: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, _ := setupUploadTestService(t)
			ctx := context.Background()

			_, err := svc.db.Exec(`CREATE TABLE app_settings (
				key TEXT PRIMARY KEY, value TEXT NOT NULL DEFAULT '', updated_at DATETIME DEFAULT CURRENT_TIMESTAMP)`)
			require.NoError(t, err)
			settings := repository.NewAppSettingsRepo(svc.db)
			ai := fakeAIConfig(t)
			for k, v := range map[string]string{
				model.SettingAutoTranslateEnabled:   "true",
				model.SettingAutoTranslateLanguages: "vi",
				model.SettingAITranslationProvider:  string(ai.Provider),
				model.SettingAITranslationAPIKey:    ai.APIKey,
				model.SettingAITranslationBaseURL:   ai.BaseURL,
				model.SettingAITranslationModel:     ai.Model,
			} {
				require.NoError(t, settings.Set(ctx, k, v))
			}
			svc.SetSettingsRepo(settings)

			for _, sub := range tt.subs {
				sub.MediaFileID = 500
				switch sub.FilePath {
				case "ass":
					sub.FilePath = writeSubtitleFile(t, "movie.en.ass", validASS)
				case "srt":
					sub.FilePath = writeSubtitleFile(t, "movie."+sub.Language+".srt", validSRT)
				case "rar":
					sub.FilePath = writeSubtitleFile(t, "download.srt", "Rar!\x1a\x07\x00 not a subtitle")
				}
				require.NoError(t, svc.Create(ctx, &sub))
			}

			require.NoError(t, svc.AutoTranslateAll(ctx))

			after, err := svc.subtitleRepo.ListSystemByMediaFileID(ctx, 500)
			require.NoError(t, err)
			assert.Len(t, after, len(tt.subs)+tt.wantNew)
		})
	}
}
