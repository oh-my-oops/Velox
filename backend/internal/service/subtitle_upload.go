package service

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/thawng/velox/internal/model"
	subtitlepkg "github.com/thawng/velox/pkg/subtitle"
)

// MaxSubtitleUploadBytes caps an uploaded subtitle. Real .srt files are well
// under 200KB; 2MB leaves generous headroom while keeping a hostile upload from
// filling the NAS.
const MaxSubtitleUploadBytes = 2 << 20

// MaxSubtitleUploadsPerUser limits how many subtitles one user may attach to a
// single media file, so an authenticated account cannot spam uploads.
const MaxSubtitleUploadsPerUser = 5

// Upload validation failures. Handlers map these to 4xx responses; anything
// else is a genuine server error.
var (
	ErrSubtitleTooLarge      = errors.New("subtitle file is too large")
	ErrSubtitleBadExtension  = errors.New("unsupported subtitle format")
	ErrSubtitleNotText       = errors.New("file is not a subtitle")
	ErrSubtitleBadEncoding   = errors.New("subtitle encoding could not be determined")
	ErrSubtitleQuotaExceeded = errors.New("subtitle upload quota reached")
)

// allowedSubtitleExtensions is the v1 upload whitelist. Both are served without
// a conversion step: .srt goes through SRTToVTT, .vtt is already WebVTT.
var allowedSubtitleExtensions = map[string]string{
	".srt": "subrip",
	".vtt": "webvtt",
}

// SubtitleUploadRequest carries one user-supplied subtitle.
type SubtitleUploadRequest struct {
	Filename string
	Data     []byte
	Language string
	Title    string
	// IsShared publishes the upload to every user instead of keeping it private
	// to the uploader.
	IsShared bool
}

// uploadDir is where user uploads live, kept separate from the provider-download
// and embedded-extraction directories so deletion can be constrained to a path
// this service owns.
func (s *SubtitleService) uploadDir() string {
	return filepath.Join(s.subtitleCache, "uploaded")
}

// UploadSubtitle validates a user-supplied subtitle file, stores it under the
// upload directory and records it as a private subtitle owned by userID.
func (s *SubtitleService) UploadSubtitle(ctx context.Context, mediaID, userID int64, req SubtitleUploadRequest) (*model.Subtitle, error) {
	if s.subtitleCache == "" {
		return nil, errors.New("subtitle storage directory not configured")
	}

	codec, err := validateSubtitleUpload(req)
	if err != nil {
		return nil, err
	}

	normalized, err := subtitlepkg.NormalizeToUTF8(req.Data)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrSubtitleBadEncoding, err)
	}

	// Cue check runs on the normalised text: a Windows-1258 file would not match
	// the timestamp pattern reliably before conversion.
	if _, ok := analyzeSubtitleTimingBytes(normalized); !ok {
		return nil, ErrSubtitleNotText
	}

	mf, err := s.mediaFileRepo.GetPrimaryByMediaID(ctx, mediaID)
	if err != nil {
		return nil, fmt.Errorf("getting primary file for media %d: %w", mediaID, err)
	}

	count, err := s.subtitleRepo.CountUploadsByUser(ctx, mf.ID, userID)
	if err != nil {
		return nil, err
	}
	if count >= MaxSubtitleUploadsPerUser {
		return nil, ErrSubtitleQuotaExceeded
	}

	savePath, err := s.writeUpload(mf.ID, codec, normalized)
	if err != nil {
		return nil, err
	}

	sub := &model.Subtitle{
		MediaFileID: mf.ID,
		Language:    strings.ToLower(strings.TrimSpace(req.Language)),
		Codec:       codec,
		Title:       uploadTitle(req.Title, req.Language),
		IsEmbedded:  false,
		StreamIndex: -1,
		FilePath:    savePath,
		IsDefault:   false,
		UploadedBy:  &userID,
		IsShared:    req.IsShared,
		CreatedAt:   time.Now().UTC().Format(time.RFC3339),
	}

	if err := s.subtitleRepo.Create(ctx, sub); err != nil {
		// Do not leave the file behind if the row never landed.
		_ = os.Remove(savePath)
		return nil, fmt.Errorf("creating subtitle record: %w", err)
	}

	return sub, nil
}

// writeUpload stores the subtitle under a random filename. The name must be
// unique because subtitles carries a unique index on (media_file_id, file_path)
// for external subtitles, and two users uploading "vietsub.srt" would otherwise
// collide.
func (s *SubtitleService) writeUpload(mediaFileID int64, codec string, data []byte) (string, error) {
	dir := filepath.Join(s.uploadDir(), strconv.FormatInt(mediaFileID, 10))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("creating subtitle upload dir: %w", err)
	}

	var raw [16]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", fmt.Errorf("generating subtitle filename: %w", err)
	}

	ext := ".srt"
	if codec == "webvtt" {
		ext = ".vtt"
	}
	savePath := filepath.Join(dir, hex.EncodeToString(raw[:])+ext)

	if err := os.WriteFile(savePath, data, 0o644); err != nil {
		return "", fmt.Errorf("writing subtitle file: %w", err)
	}
	return savePath, nil
}

// validateSubtitleUpload runs the cheap checks and resolves the codec. The
// expensive content checks happen in UploadSubtitle after normalisation.
func validateSubtitleUpload(req SubtitleUploadRequest) (string, error) {
	if len(req.Data) == 0 {
		return "", ErrSubtitleNotText
	}
	if len(req.Data) > MaxSubtitleUploadBytes {
		return "", ErrSubtitleTooLarge
	}
	if strings.TrimSpace(req.Language) == "" {
		return "", errors.New("language is required")
	}

	codec, ok := allowedSubtitleExtensions[strings.ToLower(filepath.Ext(req.Filename))]
	if !ok {
		return "", ErrSubtitleBadExtension
	}

	// A provider error page or a renamed binary passes the extension check, so
	// reject anything that looks like an HTML document up front.
	if looksLikeHTMLDocument(req.Data) {
		return "", ErrSubtitleNotText
	}

	// Catch binaries here rather than letting them fall through to the encoding
	// step, which would blame the character set for what is really a wrong file.
	if looksBinary(req.Data) {
		return "", ErrSubtitleNotText
	}

	return codec, nil
}

// looksBinary reports whether the data contains NUL bytes outside of UTF-16.
//
// Text subtitles never contain NUL, but UTF-16 encodes ASCII with a zero byte in
// every other position, so a BOM-marked UTF-16 file is exempt.
func looksBinary(data []byte) bool {
	if bytes.HasPrefix(data, []byte{0xFF, 0xFE}) || bytes.HasPrefix(data, []byte{0xFE, 0xFF}) {
		return false
	}

	head := data
	if len(head) > 1024 {
		head = head[:1024]
	}
	return bytes.IndexByte(head, 0x00) >= 0
}

// uploadTitle falls back to a language-derived label when the user does not
// name the subtitle.
func uploadTitle(title, language string) string {
	if t := strings.TrimSpace(title); t != "" {
		return t
	}
	if lang := strings.TrimSpace(language); lang != "" {
		return fmt.Sprintf("%s (uploaded)", strings.ToUpper(lang))
	}
	return "Uploaded"
}
