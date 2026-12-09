package handler

import (
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/oh-my-oops/velox/internal/apperror"
	"github.com/oh-my-oops/velox/internal/apperror/mediaerr"
	"github.com/oh-my-oops/velox/internal/apperror/trickplayerr"
	"github.com/oh-my-oops/velox/internal/auth"
	"github.com/oh-my-oops/velox/internal/scanner"
	"github.com/oh-my-oops/velox/internal/service"
	"github.com/oh-my-oops/velox/internal/trickplay"
)

// validSpriteName matches exactly "sprite_N.jpg" where N is one or more digits.
var validSpriteName = regexp.MustCompile(`^sprite_\d+\.jpg$`)

// spriteKeyTTL is how long the sprite links in a manifest work. It outlasts
// the manifest's one-hour browser cache.
const spriteKeyTTL = 2 * time.Hour

// TrickplayHandler serves trickplay sprite sheets and VTT manifests.
// If the generator is nil (trickplay disabled), all endpoints return 404.
type TrickplayHandler struct {
	gen     *trickplay.Generator // nil when trickplay is disabled
	stream  *service.StreamService
	apiKeys *auth.APIKeyStore
}

func NewTrickplayHandler(gen *trickplay.Generator, stream *service.StreamService, apiKeys *auth.APIKeyStore) *TrickplayHandler {
	return &TrickplayHandler{gen: gen, stream: stream, apiKeys: apiKeys}
}

// ServeVTT serves the WebVTT manifest for a media item's trickplay thumbnails.
// If sprites haven't been generated yet, triggers async generation and returns 202.
func (h *TrickplayHandler) ServeVTT(w http.ResponseWriter, r *http.Request) {
	if h.gen == nil {
		respondErr(w, r, trickplayerr.Disabled())
		return
	}

	id, err := parseID(r, "id")
	if err != nil {
		respondErr(w, r, apperror.Validation("id", "invalid id"))
		return
	}

	vttPath := h.gen.VTTPath(id)
	if _, err = os.Stat(vttPath); os.IsNotExist(err) {
		// Trigger async generation; client should poll until 200.
		mf, fileErr := h.stream.GetPrimaryFile(r.Context(), id, 0)
		if errors.Is(fileErr, service.ErrNotFound) {
			respondErr(w, r, mediaerr.NotFound())
			return
		}
		if fileErr != nil {
			respondErr(w, r, fmt.Errorf("get primary file for trickplay: %w", fileErr))
			return
		}
		// Cloud files can't generate trickplay — URLs are short-lived and ffmpeg
		// needs random access to the full file for frame extraction.
		if scanner.IsCloudPath(mf.FilePath) {
			respondErr(w, r, trickplayerr.CloudUnsupported())
			return
		}
		h.gen.GenerateAsync(id, mf.FilePath, int(mf.Duration))
		w.WriteHeader(http.StatusAccepted) // 202: generation started, try again later
		return
	}

	vtt, err := os.ReadFile(vttPath)
	if err != nil {
		respondErr(w, r, fmt.Errorf("read trickplay manifest: %w", err))
		return
	}
	// Browsers load the sprites as images, which can't send the Authorization
	// header, so each sprite link carries a short-lived api_key.
	userID, isAdmin, _ := auth.UserFromContext(r.Context())
	key := h.apiKeys.Generate(userID, isAdmin, spriteKeyTTL)
	vtt = []byte(strings.ReplaceAll(string(vtt), ".jpg#xywh=", ".jpg?api_key="+key+"#xywh="))

	w.Header().Set("Content-Type", "text/vtt; charset=utf-8")
	w.Header().Set("Cache-Control", "private, max-age=3600")
	_, _ = w.Write(vtt)
}

// ServeSprite serves a trickplay sprite sheet image.
// sprite path value must be "sprite_N.jpg" (1-based index).
func (h *TrickplayHandler) ServeSprite(w http.ResponseWriter, r *http.Request) {
	if h.gen == nil {
		respondErr(w, r, trickplayerr.Disabled())
		return
	}

	id, err := parseID(r, "id")
	if err != nil {
		respondErr(w, r, apperror.Validation("id", "invalid id"))
		return
	}

	sprite := r.PathValue("sprite")
	// Sanitize: only allow "sprite_N.jpg" to prevent path traversal.
	if !validSpriteName.MatchString(sprite) {
		respondErr(w, r, apperror.Validation("sprite", "invalid sprite name"))
		return
	}

	spritePath := filepath.Join(h.gen.MediaDir(id), sprite)
	if _, err := os.Stat(spritePath); os.IsNotExist(err) {
		respondErr(w, r, trickplayerr.SpriteNotFound())
		return
	}

	w.Header().Set("Content-Type", "image/jpeg")
	w.Header().Set("Cache-Control", "private, max-age=86400")
	http.ServeFile(w, r, spritePath)
}
