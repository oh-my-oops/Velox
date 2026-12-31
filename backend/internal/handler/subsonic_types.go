package handler

import (
	"encoding/xml"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/oh-my-oops/velox/internal/model"
	"github.com/oh-my-oops/velox/internal/service"
)

// subsonicResponse is the <subsonic-response> element, or the
// "subsonic-response" object in JSON. Each endpoint fills one payload field.
// Lists inside payloads are never nil, so JSON clients always get arrays.
type subsonicResponse struct {
	XMLName       xml.Name `xml:"subsonic-response" json:"-"`
	Xmlns         string   `xml:"xmlns,attr" json:"-"`
	Status        string   `xml:"status,attr" json:"status"`
	Version       string   `xml:"version,attr" json:"version"`
	Type          string   `xml:"type,attr" json:"type"`
	ServerVersion string   `xml:"serverVersion,attr" json:"serverVersion"`
	OpenSubsonic  bool     `xml:"openSubsonic,attr" json:"openSubsonic"`

	Error                  *subsonicErrorBody    `xml:"error,omitempty" json:"error,omitempty"`
	License                *subsonicLicense      `xml:"license,omitempty" json:"license,omitempty"`
	OpenSubsonicExtensions []subsonicExtension   `xml:"openSubsonicExtensions,omitempty" json:"openSubsonicExtensions,omitempty"`
	User                   *subsonicUser         `xml:"user,omitempty" json:"user,omitempty"`
	MusicFolders           *subsonicMusicFolders `xml:"musicFolders,omitempty" json:"musicFolders,omitempty"`
	Artists                *subsonicArtists      `xml:"artists,omitempty" json:"artists,omitempty"`
	Artist                 *subsonicArtist       `xml:"artist,omitempty" json:"artist,omitempty"`
	Album                  *subsonicAlbum        `xml:"album,omitempty" json:"album,omitempty"`
	Song                   *subsonicSong         `xml:"song,omitempty" json:"song,omitempty"`
	Genres                 *subsonicGenres       `xml:"genres,omitempty" json:"genres,omitempty"`
	AlbumList2             *subsonicAlbumList    `xml:"albumList2,omitempty" json:"albumList2,omitempty"`
	RandomSongs            *subsonicSongs        `xml:"randomSongs,omitempty" json:"randomSongs,omitempty"`
	SongsByGenre           *subsonicSongs        `xml:"songsByGenre,omitempty" json:"songsByGenre,omitempty"`
	SimilarSongs2          *subsonicSongs        `xml:"similarSongs2,omitempty" json:"similarSongs2,omitempty"`
	SearchResult3          *subsonicSearchResult `xml:"searchResult3,omitempty" json:"searchResult3,omitempty"`
	Starred2               *subsonicSearchResult `xml:"starred2,omitempty" json:"starred2,omitempty"`
	Playlists              *subsonicPlaylists    `xml:"playlists,omitempty" json:"playlists,omitempty"`
	Playlist               *subsonicPlaylist     `xml:"playlist,omitempty" json:"playlist,omitempty"`
	Lyrics                 *subsonicLyrics       `xml:"lyrics,omitempty" json:"lyrics,omitempty"`
	LyricsList             *subsonicLyricsList   `xml:"lyricsList,omitempty" json:"lyricsList,omitempty"`
}

type subsonicErrorBody struct {
	Code    int    `xml:"code,attr" json:"code"`
	Message string `xml:"message,attr" json:"message"`
}

type subsonicLicense struct {
	Valid bool `xml:"valid,attr" json:"valid"`
}

type subsonicExtension struct {
	Name     string `xml:"name,attr" json:"name"`
	Versions []int  `xml:"versions" json:"versions"`
}

type subsonicUser struct {
	Username            string  `xml:"username,attr" json:"username"`
	ScrobblingEnabled   bool    `xml:"scrobblingEnabled,attr" json:"scrobblingEnabled"`
	AdminRole           bool    `xml:"adminRole,attr" json:"adminRole"`
	SettingsRole        bool    `xml:"settingsRole,attr" json:"settingsRole"`
	DownloadRole        bool    `xml:"downloadRole,attr" json:"downloadRole"`
	UploadRole          bool    `xml:"uploadRole,attr" json:"uploadRole"`
	PlaylistRole        bool    `xml:"playlistRole,attr" json:"playlistRole"`
	CoverArtRole        bool    `xml:"coverArtRole,attr" json:"coverArtRole"`
	CommentRole         bool    `xml:"commentRole,attr" json:"commentRole"`
	PodcastRole         bool    `xml:"podcastRole,attr" json:"podcastRole"`
	StreamRole          bool    `xml:"streamRole,attr" json:"streamRole"`
	JukeboxRole         bool    `xml:"jukeboxRole,attr" json:"jukeboxRole"`
	ShareRole           bool    `xml:"shareRole,attr" json:"shareRole"`
	VideoConversionRole bool    `xml:"videoConversionRole,attr" json:"videoConversionRole"`
	Folder              []int64 `xml:"folder" json:"folder"`
}

type subsonicMusicFolders struct {
	MusicFolder []subsonicMusicFolder `xml:"musicFolder" json:"musicFolder"`
}

type subsonicMusicFolder struct {
	ID   int64  `xml:"id,attr" json:"id"`
	Name string `xml:"name,attr" json:"name"`
}

type subsonicArtists struct {
	IgnoredArticles string          `xml:"ignoredArticles,attr" json:"ignoredArticles"`
	Index           []subsonicIndex `xml:"index" json:"index"`
}

type subsonicIndex struct {
	Name   string           `xml:"name,attr" json:"name"`
	Artist []subsonicArtist `xml:"artist" json:"artist"`
}

type subsonicArtist struct {
	ID         string          `xml:"id,attr" json:"id"`
	Name       string          `xml:"name,attr" json:"name"`
	CoverArt   string          `xml:"coverArt,attr,omitempty" json:"coverArt,omitempty"`
	AlbumCount int             `xml:"albumCount,attr" json:"albumCount"`
	Starred    string          `xml:"starred,attr,omitempty" json:"starred,omitempty"`
	Album      []subsonicAlbum `xml:"album,omitempty" json:"album,omitempty"`
}

type subsonicAlbum struct {
	ID        string         `xml:"id,attr" json:"id"`
	Name      string         `xml:"name,attr" json:"name"`
	Title     string         `xml:"title,attr" json:"title"`
	Artist    string         `xml:"artist,attr,omitempty" json:"artist,omitempty"`
	ArtistID  string         `xml:"artistId,attr,omitempty" json:"artistId,omitempty"`
	CoverArt  string         `xml:"coverArt,attr,omitempty" json:"coverArt,omitempty"`
	SongCount int            `xml:"songCount,attr" json:"songCount"`
	Duration  int            `xml:"duration,attr" json:"duration"`
	Created   string         `xml:"created,attr" json:"created"`
	Starred   string         `xml:"starred,attr,omitempty" json:"starred,omitempty"`
	Year      int            `xml:"year,attr,omitempty" json:"year,omitempty"`
	Genre     string         `xml:"genre,attr,omitempty" json:"genre,omitempty"`
	Song      []subsonicSong `xml:"song,omitempty" json:"song,omitempty"`
}

// subsonicSong is a Subsonic "Child" that is a track.
type subsonicSong struct {
	ID           string              `xml:"id,attr" json:"id"`
	Parent       string              `xml:"parent,attr" json:"parent"`
	IsDir        bool                `xml:"isDir,attr" json:"isDir"`
	Title        string              `xml:"title,attr" json:"title"`
	Album        string              `xml:"album,attr,omitempty" json:"album,omitempty"`
	Artist       string              `xml:"artist,attr,omitempty" json:"artist,omitempty"`
	Track        int                 `xml:"track,attr,omitempty" json:"track,omitempty"`
	Year         int                 `xml:"year,attr,omitempty" json:"year,omitempty"`
	Genre        string              `xml:"genre,attr,omitempty" json:"genre,omitempty"`
	CoverArt     string              `xml:"coverArt,attr,omitempty" json:"coverArt,omitempty"`
	Size         int64               `xml:"size,attr" json:"size"`
	ContentType  string              `xml:"contentType,attr" json:"contentType"`
	Suffix       string              `xml:"suffix,attr" json:"suffix"`
	Duration     int                 `xml:"duration,attr" json:"duration"`
	BitRate      int                 `xml:"bitRate,attr" json:"bitRate"`
	BitDepth     int                 `xml:"bitDepth,attr,omitempty" json:"bitDepth,omitempty"`
	SamplingRate int                 `xml:"samplingRate,attr,omitempty" json:"samplingRate,omitempty"`
	ChannelCount int                 `xml:"channelCount,attr,omitempty" json:"channelCount,omitempty"`
	Path         string              `xml:"path,attr" json:"path"`
	PlayCount    int                 `xml:"playCount,attr,omitempty" json:"playCount,omitempty"`
	DiscNumber   int                 `xml:"discNumber,attr,omitempty" json:"discNumber,omitempty"`
	Created      string              `xml:"created,attr" json:"created"`
	AlbumID      string              `xml:"albumId,attr" json:"albumId"`
	ArtistID     string              `xml:"artistId,attr,omitempty" json:"artistId,omitempty"`
	Type         string              `xml:"type,attr" json:"type"`
	MediaType    string              `xml:"mediaType,attr" json:"mediaType"`
	Starred      string              `xml:"starred,attr,omitempty" json:"starred,omitempty"`
	ReplayGain   *subsonicReplayGain `xml:"replayGain,omitempty" json:"replayGain,omitempty"`
}

type subsonicReplayGain struct {
	TrackGain float64 `xml:"trackGain,attr" json:"trackGain"`
	AlbumGain float64 `xml:"albumGain,attr" json:"albumGain"`
	TrackPeak float64 `xml:"trackPeak,attr" json:"trackPeak"`
	AlbumPeak float64 `xml:"albumPeak,attr" json:"albumPeak"`
}

type subsonicGenres struct {
	Genre []subsonicGenre `xml:"genre" json:"genre"`
}

type subsonicGenre struct {
	Value      string `xml:",chardata" json:"value"`
	SongCount  int    `xml:"songCount,attr" json:"songCount"`
	AlbumCount int    `xml:"albumCount,attr" json:"albumCount"`
}

type subsonicAlbumList struct {
	Album []subsonicAlbum `xml:"album" json:"album"`
}

type subsonicSongs struct {
	Song []subsonicSong `xml:"song" json:"song"`
}

// subsonicSearchResult is searchResult3 and starred2.
type subsonicSearchResult struct {
	Artist []subsonicArtist `xml:"artist" json:"artist"`
	Album  []subsonicAlbum  `xml:"album" json:"album"`
	Song   []subsonicSong   `xml:"song" json:"song"`
}

type subsonicPlaylists struct {
	Playlist []subsonicPlaylist `xml:"playlist" json:"playlist"`
}

type subsonicPlaylist struct {
	ID        string         `xml:"id,attr" json:"id"`
	Name      string         `xml:"name,attr" json:"name"`
	Owner     string         `xml:"owner,attr" json:"owner"`
	Public    bool           `xml:"public,attr" json:"public"`
	SongCount int            `xml:"songCount,attr" json:"songCount"`
	Duration  int            `xml:"duration,attr" json:"duration"`
	Created   string         `xml:"created,attr" json:"created"`
	Changed   string         `xml:"changed,attr" json:"changed"`
	CoverArt  string         `xml:"coverArt,attr,omitempty" json:"coverArt,omitempty"`
	Entry     []subsonicSong `xml:"entry,omitempty" json:"entry,omitempty"`
}

type subsonicLyrics struct {
	Artist string `xml:"artist,attr,omitempty" json:"artist,omitempty"`
	Title  string `xml:"title,attr,omitempty" json:"title,omitempty"`
	Value  string `xml:",chardata" json:"value"`
}

type subsonicLyricsList struct {
	StructuredLyrics []subsonicStructuredLyrics `xml:"structuredLyrics" json:"structuredLyrics"`
}

type subsonicStructuredLyrics struct {
	DisplayArtist string               `xml:"displayArtist,attr,omitempty" json:"displayArtist,omitempty"`
	DisplayTitle  string               `xml:"displayTitle,attr,omitempty" json:"displayTitle,omitempty"`
	Lang          string               `xml:"lang,attr" json:"lang"`
	Synced        bool                 `xml:"synced,attr" json:"synced"`
	Line          []subsonicLyricsLine `xml:"line" json:"line"`
}

type subsonicLyricsLine struct {
	Start *int64 `xml:"start,attr,omitempty" json:"start,omitempty"` // ms; nil when not synced
	Value string `xml:",chardata" json:"value"`
}

// Cover art IDs say what they belong to: al-12, ar-3, tr-7, pl-2.
const (
	coverAlbum    = "al-"
	coverArtist   = "ar-"
	coverTrack    = "tr-"
	coverPlaylist = "pl-"
)

func subsonicID(id int64) string { return strconv.FormatInt(id, 10) }

func subsonicTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.UTC().Format(time.RFC3339)
}

// starredTime is the starred attribute for an item: "" when not a favorite.
func starredTime(starred map[int64]time.Time, id int64) string {
	if at, ok := starred[id]; ok {
		return subsonicTime(at)
	}
	return ""
}

func toSubsonicArtist(a model.MusicArtist, starred map[int64]time.Time) subsonicArtist {
	out := subsonicArtist{
		ID: subsonicID(a.ID), Name: a.Name, AlbumCount: a.AlbumCount,
		Starred: starredTime(starred, a.ID),
	}
	if a.ImagePath != "" {
		out.CoverArt = coverArtist + out.ID
	}
	return out
}

func toSubsonicAlbum(a model.MusicAlbum, starred map[int64]time.Time) subsonicAlbum {
	out := subsonicAlbum{
		ID: subsonicID(a.ID), Name: a.Title, Title: a.Title, Artist: a.ArtistName,
		SongCount: a.TrackCount, Duration: int(a.Duration), Created: subsonicTime(a.CreatedAt),
		Starred: starredTime(starred, a.ID), Year: a.Year, Genre: a.Genre,
	}
	if a.ArtistID != nil {
		out.ArtistID = subsonicID(*a.ArtistID)
	}
	if a.CoverPath != "" {
		out.CoverArt = coverAlbum + out.ID
	}
	return out
}

func toSubsonicSong(t model.MusicTrack, starred map[int64]time.Time) subsonicSong {
	ext := strings.TrimPrefix(strings.ToLower(filepath.Ext(t.FilePath)), ".")
	out := subsonicSong{
		ID: subsonicID(t.ID), Parent: subsonicID(t.AlbumID), Title: t.Title,
		Album: t.AlbumTitle, Artist: t.ArtistName, Track: t.TrackNumber, Year: t.Year, Genre: t.Genre,
		Size: t.FileSize, ContentType: service.AudioContentType(t.FilePath), Suffix: ext,
		Duration: int(t.Duration), BitRate: int(t.Bitrate / 1000),
		BitDepth: t.BitDepth, SamplingRate: t.SampleRate, ChannelCount: t.Channels,
		// Not the server path: artist/album/file, as clients show or sort by it.
		Path:      filepath.Join(t.AlbumArtistName, t.AlbumTitle, filepath.Base(t.FilePath)),
		PlayCount: t.PlayCount, DiscNumber: t.DiscNumber, Created: subsonicTime(t.CreatedAt),
		AlbumID: subsonicID(t.AlbumID), Type: "music", MediaType: "song",
		Starred: starredTime(starred, t.ID),
	}
	if t.ArtistID != nil {
		out.ArtistID = subsonicID(*t.ArtistID)
	}
	if t.CoverPath != "" {
		out.CoverArt = coverAlbum + out.AlbumID
	}
	if rg := t.ReplayGain; rg != nil {
		out.ReplayGain = &subsonicReplayGain{
			TrackGain: rg.TrackGain, AlbumGain: rg.AlbumGain, TrackPeak: rg.TrackPeak, AlbumPeak: rg.AlbumPeak,
		}
	}
	return out
}
