package scanner

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/oh-my-oops/velox/internal/model"
	"github.com/oh-my-oops/velox/pkg/ffmpegbin"
)

// coverNames are the folder image names used as album art, best first.
var coverNames = []string{"cover", "folder", "front", "album", "albumart"}

var coverExts = map[string]bool{".jpg": true, ".jpeg": true, ".png": true, ".webp": true}

// ensureAlbumCover gives an album a cover from a folder image or, failing
// that, the picture embedded in audioPath. It keeps the current cover when
// neither exists. Only one track per album and scan gets to try.
func (s *MusicScanner) ensureAlbumCover(ctx context.Context, sc *musicScan, albumID int64, audioPath string, hasEmbedded bool) {
	if _, tried := sc.coverTried.LoadOrStore(albumID, true); tried {
		return
	}

	var data []byte
	if p := sc.folderCover(filepath.Dir(audioPath)); p != "" {
		var err error
		if data, err = os.ReadFile(p); err != nil {
			log.Printf("music scan: read cover %s: %v", p, err)
		}
	}
	if data == nil && hasEmbedded {
		data = extractEmbeddedCover(ctx, audioPath)
	}
	if data == nil {
		// Another track of the album may still carry art.
		sc.coverTried.Delete(albumID)
		return
	}

	localPath, meta, err := s.images.Save("album", albumID, "cover", data)
	if err != nil {
		log.Printf("music scan: save cover for album %d: %v", albumID, err)
		return
	}
	if err := s.imageMeta.Upsert(ctx, &model.ImageMetadata{
		Path: localPath, Blurhash: meta.Blurhash, Width: meta.Width, Height: meta.Height,
	}); err != nil {
		log.Printf("music scan: save cover metadata for album %d: %v", albumID, err)
	}
	if err := s.repo.SetAlbumCover(ctx, albumID, localPath); err != nil {
		log.Printf("music scan: set cover for album %d: %v", albumID, err)
	}
}

// folderCover returns the album art file for a track folder, also looking one
// level up from CD1/Disc 2 folders. Lookups are cached for the scan.
func (sc *musicScan) folderCover(dir string) string {
	if v, ok := sc.folderCovers.Load(dir); ok {
		p, _ := v.(string)
		return p
	}
	p := findCoverFile(dir)
	if p == "" && discFolderRe.MatchString(filepath.Base(dir)) {
		p = findCoverFile(filepath.Dir(dir))
	}
	sc.folderCovers.Store(dir, p)
	return p
}

func findCoverFile(dir string) string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return ""
	}
	for _, want := range coverNames {
		for _, e := range entries {
			name := strings.ToLower(e.Name())
			ext := filepath.Ext(name)
			if !e.IsDir() && coverExts[ext] && strings.TrimSuffix(name, ext) == want {
				return filepath.Join(dir, e.Name())
			}
		}
	}
	return ""
}

// extractEmbeddedCover returns the attached picture of an audio file as
// JPEG/PNG/WebP bytes, or nil.
func extractEmbeddedCover(ctx context.Context, path string) []byte {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	extract := func(codecArgs ...string) []byte {
		args := append([]string{"-v", "error", "-i", path, "-map", "0:v:0", "-frames:v", "1"}, codecArgs...)
		args = append(args, "-f", "image2pipe", "-")
		out, err := exec.CommandContext(ctx, ffmpegbin.FFmpeg(), args...).Output()
		if err != nil || len(out) == 0 {
			return nil
		}
		switch http.DetectContentType(out) {
		case "image/jpeg", "image/png", "image/webp":
			return out
		}
		return nil
	}

	if data := extract("-c:v", "copy"); data != nil {
		return data
	}
	// Pictures stored as BMP/GIF/TIFF: re-encode to JPEG.
	return extract("-c:v", "mjpeg", "-q:v", "2")
}
