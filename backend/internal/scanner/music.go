package scanner

import (
	"context"
	"fmt"
	"io/fs"
	"log"
	"math"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/oh-my-oops/velox/internal/model"
	"github.com/oh-my-oops/velox/internal/repository"
	"github.com/oh-my-oops/velox/internal/storage"
	"github.com/oh-my-oops/velox/pkg/ffprobe"
)

// AudioExtensions is the set of file extensions music libraries index.
var AudioExtensions = map[string]bool{
	".flac": true, ".mp3": true, ".m4a": true, ".aac": true,
	".ogg": true, ".oga": true, ".opus": true, ".wav": true,
	".aif": true, ".aiff": true, ".ape": true, ".wv": true,
	".dsf": true, ".dff": true, ".wma": true, ".tta": true,
}

// IsAudioFile checks if a file path has an audio extension.
func IsAudioFile(path string) bool {
	return AudioExtensions[strings.ToLower(filepath.Ext(path))]
}

// MusicScanner indexes the audio files of libraries with type "music".
type MusicScanner struct {
	repo        *repository.MusicRepo
	scanJobRepo *repository.ScanJobRepo
	imageMeta   *repository.ImageMetadataRepo
	images      *storage.ImageStorage
	afterScan   func(libraryID int64, force bool)

	mu    sync.Mutex
	locks map[int64]*sync.Mutex // one scan per library at a time
}

func NewMusicScanner(repo *repository.MusicRepo, scanJobRepo *repository.ScanJobRepo, imageMeta *repository.ImageMetadataRepo, images *storage.ImageStorage) *MusicScanner {
	return &MusicScanner{
		repo:        repo,
		scanJobRepo: scanJobRepo,
		imageMeta:   imageMeta,
		images:      images,
		locks:       make(map[int64]*sync.Mutex),
	}
}

// SetAfterScan registers a hook started in the background after every
// completed scan (online metadata lookups).
func (s *MusicScanner) SetAfterScan(fn func(libraryID int64, force bool)) {
	s.afterScan = fn
}

// musicScan is the state of one library scan, shared by its workers.
type musicScan struct {
	lib          *model.Library
	force        bool
	known        map[string]repository.MusicTrackFile
	folderCovers sync.Map // dir -> cover file path ("" = none)
	coverTried   sync.Map // album id -> true

	mu    sync.Mutex
	added []repository.MusicTrackFile // rows created by this scan
}

// Run scans a music library for a job RunJob has already started, then
// completes or fails the job.
func (s *MusicScanner) Run(ctx context.Context, lib *model.Library, job *model.ScanJob, force bool) error {
	lock := s.libraryLock(lib.ID)
	lock.Lock()
	defer lock.Unlock()

	known, err := s.repo.ListTrackFiles(ctx, lib.ID)
	if err != nil {
		_ = s.scanJobRepo.Fail(ctx, job.ID, err.Error())
		return err
	}

	files, keep := discoverAudio(lib.Paths, known)
	job.TotalFiles = len(files)
	sc := &musicScan{lib: lib, force: force, known: known}

	type fileResult struct {
		path  string
		isNew bool
		err   error
	}
	const workerCount = 4
	pathCh := make(chan string, workerCount)
	resultCh := make(chan fileResult, len(files))

	var wg sync.WaitGroup
	for range workerCount {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for path := range pathCh {
				isNew, err := s.processFile(ctx, sc, path)
				resultCh <- fileResult{path: path, isNew: isNew, err: err}
			}
		}()
	}
feedLoop:
	for _, path := range files {
		select {
		case pathCh <- path:
		case <-ctx.Done():
			break feedLoop
		}
	}
	close(pathCh)
	wg.Wait()
	close(resultCh)

	var processed, newFiles, errCount int
	var errorLog []string
	for res := range resultCh {
		processed++
		if res.err != nil {
			errCount++
			errorLog = append(errorLog, fmt.Sprintf("%s: %v", res.path, res.err))
			log.Printf("music scan error for %s: %v", res.path, res.err)
		} else if res.isNew {
			newFiles++
		}
		if processed%10 == 0 {
			_ = s.scanJobRepo.UpdateProgress(ctx, job.ID, processed)
		}
	}

	if ctx.Err() == nil {
		seen := make(map[string]bool, len(files))
		for _, f := range files {
			seen[f] = true
		}
		if err := s.removeMissing(ctx, sc, seen, keep); err != nil {
			errCount++
			errorLog = append(errorLog, err.Error())
			log.Printf("music scan library %d: %v", lib.ID, err)
		}
	}

	job.NewFiles = newFiles
	job.Errors = errCount
	if err := s.scanJobRepo.Complete(ctx, job.ID, job.TotalFiles, newFiles, errCount, strings.Join(errorLog, "\n")); err != nil {
		return fmt.Errorf("completing scan job: %w", err)
	}

	if s.afterScan != nil {
		go s.afterScan(lib.ID, force)
	}
	return nil
}

func (s *MusicScanner) libraryLock(libraryID int64) *sync.Mutex {
	s.mu.Lock()
	defer s.mu.Unlock()
	l, ok := s.locks[libraryID]
	if !ok {
		l = &sync.Mutex{}
		s.locks[libraryID] = l
	}
	return l
}

// discoverAudio lists the audio files under the library roots. keep holds
// the roots and folders that could not be read: tracks under them are kept
// even though their files weren't seen, so an unmounted share or a flaky NAS
// doesn't wipe the library.
func discoverAudio(roots []string, known map[string]repository.MusicTrackFile) (files, keep []string) {
	for _, root := range roots {
		root = filepath.Clean(root)
		if _, err := os.Stat(root); err != nil {
			log.Printf("music scan: library path %s unreachable: %v", root, err)
			keep = append(keep, root)
			continue
		}

		found := 0
		_ = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				log.Printf("music scan: cannot read %s: %v", path, err)
				keep = append(keep, path)
				if d != nil && d.IsDir() {
					return filepath.SkipDir
				}
				return nil
			}
			name := d.Name()
			if d.IsDir() {
				// Synology thumbnail folders and hidden folders hold no music.
				if path != root && (name == "@eaDir" || strings.HasPrefix(name, ".")) {
					return filepath.SkipDir
				}
				return nil
			}
			// "._x.flac" files are macOS metadata written to network shares.
			if IsAudioFile(path) && !strings.HasPrefix(name, "._") {
				files = append(files, path)
				found++
			}
			return nil
		})

		if found == 0 {
			for path := range known {
				if isUnder(path, root) {
					log.Printf("music scan: %s has no audio files but the library has tracks there; keeping them (unmounted share?)", root)
					keep = append(keep, root)
					break
				}
			}
		}
	}
	return files, keep
}

func isUnder(path, dir string) bool {
	return path == dir || strings.HasPrefix(path, dir+string(filepath.Separator))
}

// processFile indexes one audio file. It skips files whose size and mtime
// match the stored row unless the scan is forced.
func (s *MusicScanner) processFile(ctx context.Context, sc *musicScan, path string) (bool, error) {
	info, err := os.Stat(path)
	if err != nil {
		return false, err
	}
	prev, existed := sc.known[path]
	mtime := info.ModTime().Unix()
	if existed && !sc.force && prev.Size == info.Size() && prev.Mtime == mtime {
		return false, nil
	}

	probeCtx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	probe, err := ffprobe.ProbeAudio(probeCtx, path)
	if err != nil {
		return false, fmt.Errorf("probe: %w", err)
	}

	tags := parseAudioTags(probe.Tags)
	names := resolveTrackNames(tags, path)
	libID := sc.lib.ID

	albumArtistMBID := tags.AlbumArtistMBID
	sameArtist := nameKey(names.Artist) == nameKey(names.AlbumArtist)
	if albumArtistMBID == "" && sameArtist {
		albumArtistMBID = tags.ArtistMBID
	}
	albumArtistID, err := s.repo.UpsertArtist(ctx, libID, names.AlbumArtist, nameKey(names.AlbumArtist), albumArtistMBID)
	if err != nil {
		return false, err
	}
	trackArtistID := albumArtistID
	if !sameArtist {
		if trackArtistID, err = s.repo.UpsertArtist(ctx, libID, names.Artist, nameKey(names.Artist), tags.ArtistMBID); err != nil {
			return false, err
		}
	}

	albumID, coverPath, err := s.repo.UpsertAlbum(ctx, &model.MusicAlbum{
		LibraryID:     libID,
		ArtistID:      &albumArtistID,
		Title:         names.Album,
		Year:          tags.Year,
		Genre:         tags.Genre,
		MusicBrainzID: tags.AlbumMBID,
	}, names.AlbumKey)
	if err != nil {
		return false, err
	}

	disc := tags.Disc
	if disc == 0 {
		disc = 1
	}
	track := &model.MusicTrack{
		LibraryID:      libID,
		AlbumID:        albumID,
		ArtistID:       &trackArtistID,
		Title:          names.Title,
		ArtistName:     names.Artist,
		TrackNumber:    tags.Track,
		DiscNumber:     disc,
		Duration:       probe.Duration,
		Year:           tags.Year,
		Genre:          tags.Genre,
		Container:      probe.Container,
		Codec:          probe.Codec,
		Bitrate:        probe.Bitrate,
		SampleRate:     probe.SampleRate,
		BitDepth:       probe.BitDepth,
		Channels:       probe.Channels,
		FilePath:       path,
		FileSize:       info.Size(),
		FileMtime:      mtime,
		EmbeddedLyrics: tags.Lyrics,
		ReplayGainTags: tags.ReplayGain,
	}
	id, err := s.repo.UpsertTrack(ctx, track)
	if err != nil {
		return false, err
	}

	if coverPath == "" || sc.force {
		s.ensureAlbumCover(ctx, sc, albumID, path, probe.HasCoverArt)
	}

	if !existed {
		sc.mu.Lock()
		sc.added = append(sc.added, repository.MusicTrackFile{
			ID: id, Size: info.Size(), Mtime: mtime, Title: names.Title, Duration: probe.Duration,
		})
		sc.mu.Unlock()
	}
	return !existed, nil
}

// removeMissing deletes tracks whose files are gone, except under folders
// that could not be read. A vanished file that matches a newly found one
// (same size and duration) was renamed or moved: its playlist entries move to
// the new row first. Albums and artists left empty go too.
func (s *MusicScanner) removeMissing(ctx context.Context, sc *musicScan, seen map[string]bool, keep []string) error {
	var missing []int64
	for path, f := range sc.known {
		if seen[path] || underAny(path, keep) {
			continue
		}
		if i := renamedCopy(sc.added, f); i >= 0 {
			if err := s.repo.MovePlaylistItems(ctx, f.ID, sc.added[i].ID); err != nil {
				return err
			}
			if err := s.repo.MovePlays(ctx, f.ID, sc.added[i].ID); err != nil {
				return err
			}
			sc.added = append(sc.added[:i], sc.added[i+1:]...)
		}
		missing = append(missing, f.ID)
	}
	if err := s.repo.DeleteTracks(ctx, missing); err != nil {
		return err
	}

	variousID, err := s.repo.UpsertArtist(ctx, sc.lib.ID, model.VariousArtists, nameKey(model.VariousArtists), "")
	if err != nil {
		return err
	}
	if err := s.repo.MarkFolderCompilations(ctx, sc.lib.ID, variousID); err != nil {
		return err
	}

	albumIDs, artistIDs, err := s.repo.DeleteOrphans(ctx, sc.lib.ID)
	if err != nil {
		return err
	}
	var imagePaths []string
	for _, id := range albumIDs {
		_ = s.images.Delete("album", id, "cover")
		imagePaths = append(imagePaths, fmt.Sprintf("local://album/%d/cover.jpg", id))
	}
	for _, id := range artistIDs {
		_ = s.images.Delete("artist", id, "cover")
		imagePaths = append(imagePaths, fmt.Sprintf("local://artist/%d/cover.jpg", id))
	}
	if err := s.imageMeta.DeleteBatch(ctx, imagePaths); err != nil {
		return fmt.Errorf("delete image metadata: %w", err)
	}

	if len(missing) > 0 || len(albumIDs) > 0 {
		log.Printf("music scan library %d: removed %d tracks, %d albums, %d artists",
			sc.lib.ID, len(missing), len(albumIDs), len(artistIDs))
	}
	return nil
}

// renamedCopy returns the index of the added file that looks like gone moved
// to a new path, or -1. Untagged files take their title from the file name,
// so a title match only breaks ties between same-size, same-length files.
func renamedCopy(added []repository.MusicTrackFile, gone repository.MusicTrackFile) int {
	match := -1
	for i, a := range added {
		if a.Size != gone.Size || math.Abs(a.Duration-gone.Duration) >= 1 {
			continue
		}
		if a.Title == gone.Title {
			return i
		}
		if match < 0 {
			match = i
		}
	}
	return match
}

func underAny(path string, dirs []string) bool {
	for _, d := range dirs {
		if isUnder(path, d) {
			return true
		}
	}
	return false
}
