package scanner

import (
	"context"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/oh-my-oops/velox/internal/model"
	"github.com/oh-my-oops/velox/internal/repository"
	"github.com/oh-my-oops/velox/internal/storage"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoudnessAnalyzer(t *testing.T) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("ffmpeg not installed")
	}
	ctx := context.Background()
	root := t.TempDir()
	flac := []string{"-c:a", "flac"}
	album := map[string]string{"artist": "A", "album_artist": "A", "album": "Levels"}
	withTags := func(extra map[string]string) map[string]string {
		tags := map[string]string{}
		for k, v := range album {
			tags[k] = v
		}
		for k, v := range extra {
			tags[k] = v
		}
		return tags
	}
	// The test tone measures -21.8 LUFS with a -18.1 dBFS peak.
	tone := filepath.Join(root, "Levels", "01.flac")
	makeAudio(t, tone, flac, withTags(map[string]string{"title": "Tone", "track": "1"}), "")
	makeAudio(t, filepath.Join(root, "Levels", "02.flac"), flac, withTags(map[string]string{
		"title": "Tagged", "track": "2", "REPLAYGAIN_TRACK_GAIN": "-3.00 dB", "REPLAYGAIN_TRACK_PEAK": "0.5",
	}), "")
	silent := filepath.Join(root, "Levels", "03.flac")
	out, err := exec.Command("ffmpeg", "-v", "error", "-y", "-f", "lavfi", "-i", "anullsrc=duration=1",
		"-metadata", "title=Silence", "-metadata", "track=3", "-metadata", "artist=A",
		"-metadata", "album_artist=A", "-metadata", "album=Levels", silent).CombinedOutput()
	require.NoError(t, err, string(out))

	db := openPipelineTestDB(t)
	libraryRepo := repository.NewLibraryRepo(db)
	scanJobs := repository.NewScanJobRepo(db)
	music := repository.NewMusicRepo(db)
	lib, err := libraryRepo.Create(ctx, "Music", model.LibraryTypeMusic, []string{root})
	require.NoError(t, err)
	pipeline := NewPipeline(db, libraryRepo, nil, nil, nil, nil, nil, scanJobs, nil, nil, nil, nil)
	pipeline.SetMusicScanner(NewMusicScanner(music, scanJobs, repository.NewImageMetadataRepo(db), storage.NewImageStorage(t.TempDir())))
	f := &musicScanFixture{pipeline: pipeline, music: music, scanJobs: scanJobs, libID: lib.ID}
	f.scan(t)

	// As if the files were scanned before Velox read gain tags.
	_, err = db.Exec(`UPDATE music_tracks SET rg_track_gain = NULL, rg_track_peak = NULL`)
	require.NoError(t, err)
	analyzer := NewLoudnessAnalyzer(music)
	analyzer.Run(ctx)

	tracks := func() map[string]model.MusicTrack {
		list, listErr := music.ListTracks(ctx, repository.MusicTrackFilter{LibraryID: lib.ID, Limit: 10})
		require.NoError(t, listErr)
		byTitle := map[string]model.MusicTrack{}
		for _, tr := range list {
			byTitle[tr.Title] = tr
		}
		return byTitle
	}
	got := tracks()
	require.NotNil(t, got["Tone"].ReplayGain)
	assert.InDelta(t, 3.8, got["Tone"].ReplayGain.TrackGain, 0.11, "-18 - (-21.8)")
	assert.InDelta(t, 0.1245, got["Tone"].ReplayGain.TrackPeak, 0.002)
	require.NotNil(t, got["Tagged"].ReplayGain)
	assert.Equal(t, -3.0, got["Tagged"].ReplayGain.TrackGain, "tags read late")
	assert.Equal(t, 0.5, got["Tagged"].ReplayGain.TrackPeak)
	// The album: the energy mean of -21.8 and -15 LUFS (what -3 dB implies),
	// silence left out.
	for _, title := range []string{"Tone", "Tagged"} {
		assert.InDelta(t, -0.74, got[title].ReplayGain.AlbumGain, 0.11, title)
		assert.Equal(t, 0.5, got[title].ReplayGain.AlbumPeak, title)
	}
	require.NotNil(t, got["Silence"].ReplayGain, "silence plays at the album's gain")
	assert.Equal(t, got["Tone"].ReplayGain.AlbumGain, got["Silence"].ReplayGain.TrackGain)

	var left int
	require.NoError(t, db.QueryRow(`SELECT COUNT(*) FROM music_tracks WHERE measured_at IS NULL`).Scan(&left))
	assert.Zero(t, left, "every track analyzed, silence too")

	// A forced scan keeps the measurement; a changed file is measured again.
	job, err := pipeline.CreateJob(ctx, lib.ID)
	require.NoError(t, err)
	require.NoError(t, pipeline.RunJob(ctx, job, true))
	require.NoError(t, db.QueryRow(`SELECT COUNT(*) FROM music_tracks WHERE measured_at IS NULL`).Scan(&left))
	assert.Zero(t, left)

	out, err = exec.Command("ffmpeg", "-v", "error", "-y", "-f", "lavfi", "-i", "sine=frequency=440:duration=1:sample_rate=48000",
		"-af", "volume=0.5", "-c:a", "flac", "-metadata", "title=Tone", "-metadata", "track=1", "-metadata", "artist=A",
		"-metadata", "album_artist=A", "-metadata", "album=Levels", tone).CombinedOutput()
	require.NoError(t, err, string(out))
	f.scan(t)
	require.NoError(t, db.QueryRow(`SELECT COUNT(*) FROM music_tracks WHERE measured_at IS NULL`).Scan(&left))
	assert.Equal(t, 1, left)
	analyzer.Run(ctx)
	assert.InDelta(t, 9.8, tracks()["Tone"].ReplayGain.TrackGain, 0.11, "6 dB quieter")
}

func TestParseReplayGain(t *testing.T) {
	rg := parseReplayGain(map[string]string{
		"replaygain_track_gain": "-7.89 dB",
		"replaygain_track_peak": "0.988525",
		"replaygain_album_gain": "+1.5 DB",
		"replaygain_album_peak": "junk",
	})
	require.NotNil(t, rg.TrackGain)
	assert.Equal(t, -7.89, *rg.TrackGain)
	assert.Equal(t, 0.988525, *rg.TrackPeak)
	assert.Equal(t, 1.5, *rg.AlbumGain)
	assert.Nil(t, rg.AlbumPeak)

	// Opus: R128 gains aim 5 dB lower, in 1/256 dB steps.
	rg = parseReplayGain(map[string]string{"r128_track_gain": "-512", "r128_album_gain": "x"})
	require.NotNil(t, rg.TrackGain)
	assert.Equal(t, 3.0, *rg.TrackGain)
	assert.Nil(t, rg.AlbumGain)

	rg = parseReplayGain(map[string]string{"replaygain_track_gain": "-99 dB", "replaygain_track_peak": "0"})
	assert.Nil(t, rg.TrackGain, "beyond believable")
	assert.Nil(t, rg.TrackPeak)
}

func TestParseEBUR128(t *testing.T) {
	out := `[Parsed_ebur128_0 @ 0x7f8f780014c0] Summary:

  Integrated loudness:
    I:         -21.1 LUFS
    Threshold: -31.1 LUFS

  Loudness range:
    LRA:         0.0 LU
    Threshold: -41.1 LUFS
    LRA low:   -21.1 LUFS
    LRA high:  -21.1 LUFS

  Sample peak:
    Peak:       -6.0 dBFS
[out#0/null @ 0x555d8a226600] video:0KiB audio:431KiB`
	l, err := parseEBUR128(out)
	require.NoError(t, err)
	require.NotNil(t, l.lufs)
	assert.Equal(t, -21.1, *l.lufs)
	require.NotNil(t, l.peak)
	assert.InDelta(t, 0.501, *l.peak, 0.001)

	l, err = parseEBUR128("Summary:\n    I:         -70.0 LUFS\n    Peak:       -inf dBFS\n")
	require.NoError(t, err)
	assert.Nil(t, l.lufs, "silence")
	assert.Nil(t, l.peak)

	_, err = parseEBUR128("Error opening input")
	assert.Error(t, err)
}
