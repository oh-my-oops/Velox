package ffprobe

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"strconv"
	"strings"

	"github.com/oh-my-oops/velox/pkg/ffmpegbin"
)

// AudioProbeResult is what the music scanner reads from one audio file.
//
// It is separate from ProbeResult because music needs the tags (title,
// artist, album…) and bit depth that Probe drops, and because Probe treats an
// embedded cover picture as the file's video stream.
type AudioProbeResult struct {
	Duration    float64
	Bitrate     int64
	Container   string
	Codec       string
	SampleRate  int
	BitDepth    int // 0 for lossy codecs
	Channels    int
	Tags        map[string]string // keys lowercased; format tags win over stream tags
	HasCoverArt bool              // the file has an attached picture
}

type audioProbeOutput struct {
	Format struct {
		Duration   string            `json:"duration"`
		BitRate    string            `json:"bit_rate"`
		FormatName string            `json:"format_name"`
		Tags       map[string]string `json:"tags"`
	} `json:"format"`
	Streams []struct {
		CodecType        string            `json:"codec_type"`
		CodecName        string            `json:"codec_name"`
		SampleRate       string            `json:"sample_rate"`
		Channels         int               `json:"channels"`
		BitsPerRawSample string            `json:"bits_per_raw_sample"`
		BitsPerSample    int               `json:"bits_per_sample"`
		BitRate          string            `json:"bit_rate"`
		Tags             map[string]string `json:"tags"`
		Disposition      struct {
			AttachedPic int `json:"attached_pic"`
		} `json:"disposition"`
	} `json:"streams"`
}

// ProbeAudio runs ffprobe on an audio file. It fails when the file has no
// audio stream.
func ProbeAudio(ctx context.Context, path string) (*AudioProbeResult, error) {
	out, err := exec.CommandContext(ctx, ffmpegbin.FFprobe(),
		"-v", "quiet",
		"-print_format", "json",
		"-show_format",
		"-show_streams",
		path,
	).Output()
	if err != nil {
		return nil, fmt.Errorf("ffprobe error: %w", err)
	}

	var parsed audioProbeOutput
	if err := json.Unmarshal(out, &parsed); err != nil {
		return nil, fmt.Errorf("parse ffprobe output: %w", err)
	}

	r := &AudioProbeResult{
		Container: parsed.Format.FormatName,
		Tags:      make(map[string]string),
	}
	r.Duration, _ = strconv.ParseFloat(parsed.Format.Duration, 64)
	r.Bitrate, _ = strconv.ParseInt(parsed.Format.BitRate, 10, 64)
	for k, v := range parsed.Format.Tags {
		r.Tags[strings.ToLower(k)] = v
	}

	foundAudio := false
	for _, s := range parsed.Streams {
		switch s.CodecType {
		case "audio":
			if foundAudio {
				continue
			}
			foundAudio = true
			r.Codec = s.CodecName
			r.Channels = s.Channels
			r.SampleRate, _ = strconv.Atoi(s.SampleRate)
			r.BitDepth, _ = strconv.Atoi(s.BitsPerRawSample)
			if r.BitDepth == 0 {
				r.BitDepth = s.BitsPerSample
			}
			if r.Bitrate == 0 {
				r.Bitrate, _ = strconv.ParseInt(s.BitRate, 10, 64)
			}
			// Ogg Vorbis/Opus keep their tags on the stream, not the format.
			for k, v := range s.Tags {
				key := strings.ToLower(k)
				if _, ok := r.Tags[key]; !ok {
					r.Tags[key] = v
				}
			}
		case "video":
			if s.Disposition.AttachedPic == 1 {
				r.HasCoverArt = true
			}
		}
	}
	if !foundAudio {
		return nil, errors.New("no audio stream")
	}
	return r, nil
}
