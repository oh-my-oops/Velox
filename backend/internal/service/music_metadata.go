package service

import (
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/oh-my-oops/velox/internal/model"
	"github.com/oh-my-oops/velox/internal/repository"
	"github.com/oh-my-oops/velox/internal/storage"
	"github.com/oh-my-oops/velox/pkg/theaudiodb"
)

// maxMusicImageBytes caps a downloaded artist photo or album cover.
const maxMusicImageBytes = 10 << 20

type musicBrainzLookup interface {
	FindArtist(ctx context.Context, name string) (string, error)
	FindReleaseGroup(ctx context.Context, title, artist string) (string, error)
	CoverURL(kind, mbid string) string
}

type artistInfoLookup interface {
	ArtistByMBID(ctx context.Context, mbid string) (*theaudiodb.Artist, error)
}

// MusicMetadataService fills in what tags and folders can't give: artist
// photos and biographies (TheAudioDB) and missing album covers (Cover Art
// Archive), matched through MusicBrainz ids. Local data always wins: only
// empty fields are filled.
type MusicMetadataService struct {
	repo      *repository.MusicRepo
	imageMeta *repository.ImageMetadataRepo
	images    *storage.ImageStorage
	mb        musicBrainzLookup
	artists   artistInfoLookup
	http      *http.Client
	running   sync.Map // library id → a lookup pass is running
}

func NewMusicMetadataService(repo *repository.MusicRepo, imageMeta *repository.ImageMetadataRepo, images *storage.ImageStorage, mb musicBrainzLookup, artists artistInfoLookup) *MusicMetadataService {
	return &MusicMetadataService{
		repo:      repo,
		imageMeta: imageMeta,
		images:    images,
		mb:        mb,
		artists:   artists,
		http:      &http.Client{Timeout: 30 * time.Second},
	}
}

// LookUpLibrary looks up the artists, then the coverless albums, of a library
// that weren't looked up before (all of them when force is set). A lookup
// that fails isn't recorded, so the next scan retries it. It returns at once
// while another pass for the same library is running.
func (s *MusicMetadataService) LookUpLibrary(ctx context.Context, libraryID int64, force bool) {
	if _, busy := s.running.LoadOrStore(libraryID, true); busy {
		return
	}
	defer s.running.Delete(libraryID)

	artists, err := s.repo.ArtistsToLookUp(ctx, libraryID, force)
	if err != nil {
		log.Printf("music metadata: %v", err)
		return
	}
	for _, a := range artists {
		if ctx.Err() != nil {
			return
		}
		if err := s.lookUpArtist(ctx, a); err != nil {
			log.Printf("music metadata: artist %d (%s): %v", a.ID, a.Name, err)
		}
	}

	albums, err := s.repo.AlbumsToLookUp(ctx, libraryID, force)
	if err != nil {
		log.Printf("music metadata: %v", err)
		return
	}
	for _, a := range albums {
		if ctx.Err() != nil {
			return
		}
		if err := s.lookUpAlbumCover(ctx, a); err != nil {
			log.Printf("music metadata: album %d (%s): %v", a.ID, a.Title, err)
		}
	}

	if len(artists) > 0 || len(albums) > 0 {
		log.Printf("music metadata: library %d: looked up %d artists, %d albums", libraryID, len(artists), len(albums))
	}
}

func (s *MusicMetadataService) lookUpArtist(ctx context.Context, a repository.MusicArtistLookup) error {
	mbid := a.MBID
	if mbid == "" {
		var err error
		if mbid, err = s.mb.FindArtist(ctx, a.Name); err != nil {
			return err
		}
	}

	var imagePath, overview string
	if mbid != "" && (!a.HasImage || !a.HasOverview) {
		info, err := s.artists.ArtistByMBID(ctx, mbid)
		if err != nil {
			return err
		}
		if info != nil {
			overview = info.Biography
			if !a.HasImage && info.ThumbURL != "" {
				if imagePath, err = s.saveImage(ctx, "artist", a.ID, info.ThumbURL); err != nil {
					return err
				}
			}
		}
	}
	return s.repo.SaveArtistLookup(ctx, a.ID, mbid, imagePath, overview)
}

func (s *MusicMetadataService) lookUpAlbumCover(ctx context.Context, a repository.MusicAlbumLookup) error {
	// An MBID from the tags names a release; a search finds a release group,
	// whose cover is the one of its most typical release.
	kind, mbid := "release", a.MBID
	if mbid == "" {
		kind = "release-group"
		var err error
		if mbid, err = s.mb.FindReleaseGroup(ctx, a.Title, a.ArtistName); err != nil {
			return err
		}
	}

	if mbid != "" {
		path, err := s.saveImage(ctx, "album", a.ID, s.mb.CoverURL(kind, mbid))
		if err != nil {
			return err
		}
		if path != "" {
			if err := s.repo.SetAlbumCover(ctx, a.ID, path); err != nil {
				return err
			}
		}
	}
	return s.repo.MarkAlbumLookedUp(ctx, a.ID)
}

// saveImage downloads an image into the image store and returns its local
// path, or "" when there is no image at url (404).
func (s *MusicMetadataService) saveImage(ctx context.Context, entity string, id int64, url string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}
	resp, err := s.http.Do(req)
	if err != nil {
		return "", fmt.Errorf("download image: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return "", nil
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("download image %s: status %d", url, resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxMusicImageBytes))
	if err != nil {
		return "", fmt.Errorf("download image: %w", err)
	}

	localPath, meta, err := s.images.Save(entity, id, "cover", data)
	if err != nil {
		return "", err
	}
	if err := s.imageMeta.Upsert(ctx, &model.ImageMetadata{
		Path: localPath, Blurhash: meta.Blurhash, Width: meta.Width, Height: meta.Height,
	}); err != nil {
		return "", err
	}
	return localPath, nil
}
