package nameparser

import (
	"testing"
)

func TestParse(t *testing.T) {
	tests := []struct {
		name     string
		filename string
		want     ParsedMedia
	}{
		{
			name:     "Standard movie with year and quality",
			filename: "The.Matrix.1999.1080p.BluRay.x264.mkv",
			want: ParsedMedia{
				Title:     "The Matrix",
				Year:      1999,
				Season:    0,
				Episode:   0,
				MediaType: "movie",
				Quality:   "1080p",
				Codec:     "X264",
			},
		},
		{
			name:     "Movie with spaces",
			filename: "Inception 2010 720p BluRay.mp4",
			want: ParsedMedia{
				Title:     "Inception",
				Year:      2010,
				Season:    0,
				Episode:   0,
				MediaType: "movie",
				Quality:   "720p",
			},
		},
		{
			name:     "Movie with 4K",
			filename: "Dune.2021.4K.HDR.HEVC.mkv",
			want: ParsedMedia{
				Title:     "Dune",
				Year:      2021,
				Season:    0,
				Episode:   0,
				MediaType: "movie",
				Quality:   "4K",
				Codec:     "HEVC",
			},
		},

		// TV Series - Standard format
		{
			name:     "Series S01E01 format",
			filename: "Breaking.Bad.S01E01.Pilot.720p.mkv",
			want: ParsedMedia{
				Title:        "Breaking Bad",
				EpisodeTitle: "Pilot",
				Season:       1,
				Episode:      1,
				MediaType:    "episode",
				Quality:      "720p",
			},
		},
		{
			name:     "Series s01e01 lowercase",
			filename: "game.of.thrones.s01e01.1080p.mkv",
			want: ParsedMedia{
				Title:     "game of thrones",
				Season:    1,
				Episode:   1,
				MediaType: "episode",
				Quality:   "1080p",
			},
		},
		{
			name:     "Series with year and SxxExx",
			filename: "Doctor.Who.2005.S12E01.720p.mkv",
			want: ParsedMedia{
				Title:     "Doctor Who",
				Year:      2005,
				Season:    12,
				Episode:   1,
				MediaType: "episode",
				Quality:   "720p",
			},
		},

		// TV Series - Alternative format
		{
			name:     "Series 1x01 format",
			filename: "Friends.1x01.The.One.Where.It.All.Began.avi",
			want: ParsedMedia{
				Title:        "Friends",
				EpisodeTitle: "The One Where It All Began",
				Season:       1,
				Episode:      1,
				MediaType:    "episode",
			},
		},
		{
			name:     "Series 10x05 double digit season",
			filename: "The.Simpsons.10x05.480p.mkv",
			want: ParsedMedia{
				Title:     "The Simpsons",
				Season:    10,
				Episode:   5,
				MediaType: "episode",
				Quality:   "480p",
			},
		},

		// Multi-episode
		{
			name:     "Multi-episode S01E01E02",
			filename: "Show.S01E01E02.Title.mkv",
			want: ParsedMedia{
				Title:        "Show",
				EpisodeTitle: "Title",
				Season:       1,
				Episode:      1,
				EndEpisode:   2,
				MediaType:    "episode",
			},
		},
		{
			name:     "Multi-episode with dash",
			filename: "Anime.S01E01-E03.Batch.mkv",
			want: ParsedMedia{
				Title:        "Anime",
				EpisodeTitle: "E03 Batch",
				Season:       1,
				Episode:      1,
				EndEpisode:   3,
				MediaType:    "episode",
			},
		},

		// Daily shows / Date format
		{
			name:     "Daily show with date",
			filename: "The.Daily.Show.2024.03.15.1080p.mkv",
			want: ParsedMedia{
				Title:     "The Daily Show",
				Year:      2024,
				Season:    0,
				Episode:   0,
				MediaType: "movie",
				Quality:   "1080p",
			},
		},

		// Release group
		{
			name:     "Movie with release group brackets",
			filename: "Movie.2020.1080p.[YTS.MX].mp4",
			want: ParsedMedia{
				Title:        "Movie",
				Year:         2020,
				MediaType:    "movie",
				Quality:      "1080p",
				ReleaseGroup: "YTS.MX",
			},
		},
		{
			name:     "Movie with release group parens",
			filename: "Movie.2020.1080p.(RARBG).mkv",
			want: ParsedMedia{
				Title:        "Movie",
				Year:         2020,
				MediaType:    "movie",
				Quality:      "1080p",
				ReleaseGroup: "RARBG",
			},
		},

		// Edge cases
		{
			name:     "No year no quality",
			filename: "Some.Random.Movie.mkv",
			want: ParsedMedia{
				Title:     "Some Random Movie",
				Year:      0,
				MediaType: "movie",
			},
		},
		{
			name:     "Extra dots in title",
			filename: "S.W.A.T.2017.S01E01.720p.mkv",
			want: ParsedMedia{
				Title:     "S W A T",
				Year:      2017,
				Season:    1,
				Episode:   1,
				MediaType: "episode",
				Quality:   "720p",
			},
		},
		{
			name:     "Unicode title",
			filename: "Parásitos.2019.1080p.mkv",
			want: ParsedMedia{
				Title:     "Parásitos",
				Year:      2019,
				MediaType: "movie",
				Quality:   "1080p",
			},
		},
		{
			name:     "HEVC codec detection",
			filename: "Movie.2020.2160p.HEVC.x265.mkv",
			want: ParsedMedia{
				Title:     "Movie",
				Year:      2020,
				MediaType: "movie",
				Quality:   "2160p",
				Codec:     "HEVC",
			},
		},
		{
			name:     "VP9 codec",
			filename: "Movie.2021.1080p.VP9.webm",
			want: ParsedMedia{
				Title:     "Movie",
				Year:      2021,
				MediaType: "movie",
				Quality:   "1080p",
				Codec:     "VP9",
			},
		},
		{
			name:     "Anime triple episode",
			filename: "Anime.S01E01E02E03.1080p.mkv",
			want: ParsedMedia{
				Title:        "Anime",
				EpisodeTitle: "E03",
				Season:       1,
				Episode:      1,
				EndEpisode:   2,
				MediaType:    "episode",
				Quality:      "1080p",
			},
		},
		// Leading language/subtitle tags stripped
		{
			name:     "Movie with (Sub Viet) prefix",
			filename: "(Sub Viet) Avatar Fire and Ash 2025 2160p iT WEB-DL DD 5.1 Atmos DV H.265-ETHEL.mkv",
			want: ParsedMedia{
				Title:     "Avatar Fire and Ash",
				Year:      2025,
				MediaType: "movie",
				Quality:   "2160p",
				Codec:     "H265",
			},
		},
		{
			name:     "Movie with [Vietsub] prefix",
			filename: "[Vietsub] Some Movie 2024 1080p.mkv",
			want: ParsedMedia{
				Title:     "Some Movie",
				Year:      2024,
				MediaType: "movie",
				Quality:   "1080p",
			},
		},
		{
			name:     "Series with (Sub Viet) prefix",
			filename: "(Sub Viet) Show Name S01E05 Episode Title 720p.mkv",
			want: ParsedMedia{
				Title:        "Show Name",
				EpisodeTitle: "Episode Title",
				Season:       1,
				Episode:      5,
				MediaType:    "episode",
				Quality:      "720p",
			},
		},
		// Real-world test: Malcolm in the Middle format
		{
			name:     "Malcolm in the Middle AMZN WEB-DL",
			filename: "Malcolm in the Middle (2000) - S01E01 - Pilot (1080p AMZN WEB-DL x265 Silence).mkv",
			want: ParsedMedia{
				Title:        "Malcolm in the Middle",
				EpisodeTitle: "Pilot",
				Year:         2000,
				Season:       1,
				Episode:      1,
				MediaType:    "episode",
				Quality:      "1080p",
				Codec:        "X265",
				ReleaseGroup: "Silence",
			},
		},
		// Numbers that look like 1x01 episode markers
		{
			name:     "DD5.1x264 is audio and codec, not an episode",
			filename: "The Hangover 2009 ViE mHD BluRay DD5.1x264-TRiM.mkv",
			want: ParsedMedia{
				Title:     "The Hangover",
				Year:      2009,
				MediaType: "movie",
			},
		},
		{
			name:     "1920x1080 is a resolution, not an episode",
			filename: "Some.Movie.2019.1920x1080.mkv",
			want: ParsedMedia{
				Title:     "Some Movie",
				Year:      2019,
				MediaType: "movie",
			},
		},
		// Titles that start with a year
		{
			name:     "Year title before the release year",
			filename: "1917.2019.ViE.mHD.BluRay.DD5.1.x264-TRiM.mkv",
			want: ParsedMedia{
				Title:     "1917",
				Year:      2019,
				MediaType: "movie",
				Codec:     "X264",
			},
		},
		{
			name:     "Title starting with a year",
			filename: "2001.A.Space.Odyssey.1968.1080p.BluRay.x264-PRiME.mkv",
			want: ParsedMedia{
				Title:     "2001 A Space Odyssey",
				Year:      1968,
				MediaType: "movie",
				Quality:   "1080p",
				Codec:     "X264",
			},
		},
		{
			name:     "Release year repeated in front of the title",
			filename: "2008.WALL-E 2008 2160p BluRay REMUX HEVC-TVS.mkv",
			want: ParsedMedia{
				Title:     "WALL-E",
				Year:      2008,
				MediaType: "movie",
				Quality:   "2160p",
				Codec:     "HEVC",
			},
		},
		// Release tags before the year
		{
			name:     "ViE tag before the year",
			filename: "Batman Forever ViE 1995 720p BluRay x264-ESiR.mkv",
			want: ParsedMedia{
				Title:     "Batman Forever",
				Year:      1995,
				MediaType: "movie",
				Quality:   "720p",
				Codec:     "X264",
			},
		},
		{
			name:     "Edition tags before the year",
			filename: "Avatar.Extended.Collectors.Edition.2010.mHD.BluRay.x264-HDAT.mkv",
			want: ParsedMedia{
				Title:     "Avatar",
				Year:      2010,
				MediaType: "movie",
				Codec:     "X264",
			},
		},
		{
			name:     "French Vie is part of the title",
			filename: "La.Vie.en.Rose.2007.1080p.BluRay.mkv",
			want: ParsedMedia{
				Title:     "La Vie en Rose",
				Year:      2007,
				MediaType: "movie",
				Quality:   "1080p",
			},
		},
		{
			name:     "Junk word before the year stays in the title",
			filename: "Internal.Affairs.1990.1080p.BluRay.mkv",
			want: ParsedMedia{
				Title:     "Internal Affairs",
				Year:      1990,
				MediaType: "movie",
				Quality:   "1080p",
			},
		},
		// Alternative names
		{
			name:     "AKA name",
			filename: "Yip.Man.AKA.Ip.Man.2008.1080p.BluRay.x264-RO.mkv",
			want: ParsedMedia{
				Title:     "Yip Man",
				AltTitle:  "Ip Man",
				Year:      2008,
				MediaType: "movie",
				Quality:   "1080p",
				Codec:     "X264",
			},
		},
		{
			name:     "Index prefix without a space",
			filename: "1.Harry.Potter.and.The.Sorcerers.Stone.2001.ViE.mHD.BluRay.x264-TRiM.mkv",
			want: ParsedMedia{
				Title:     "1 Harry Potter and The Sorcerers Stone",
				AltTitle:  "Harry Potter and The Sorcerers Stone",
				Year:      2001,
				MediaType: "movie",
				Codec:     "X264",
			},
		},
		// Episodes without a season
		{
			name:     "E03 without a season",
			filename: "Wild.China.E03.Tibet.1080i.BluRay.REMUX.AVC-EPSiLON.mkv",
			want: ParsedMedia{
				Title:        "Wild China",
				EpisodeTitle: "Tibet",
				Season:       1,
				Episode:      3,
				MediaType:    "episode",
				Quality:      "1080i",
				Codec:        "AVC",
			},
		},
		{
			name:     "Ep004 without a season",
			filename: "Be My Dream Family.2021.Ep004.ViE.1080p.WEB-DL.AAC.H264-TK1.mkv",
			want: ParsedMedia{
				Title:     "Be My Dream Family",
				Year:      2021,
				Season:    1,
				Episode:   4,
				MediaType: "episode",
				Quality:   "1080p",
				Codec:     "H264",
			},
		},
		{
			name:     "Vietnamese Tap29",
			filename: "[DK][1080p]Tan.Than.Dieu.Dai.Hiep.2014.Tap29.mkv",
			want: ParsedMedia{
				Title:        "Tan Than Dieu Dai Hiep",
				Year:         2014,
				Season:       1,
				Episode:      29,
				MediaType:    "episode",
				Quality:      "1080p",
				ReleaseGroup: "DK",
			},
		},
		{
			name:     "Episode marker before the series name",
			filename: "EP23_The Legend of the Condor Heroes 2017_1080P.mkv",
			want: ParsedMedia{
				Title:     "The Legend of the Condor Heroes",
				Season:    1,
				Episode:   23,
				MediaType: "episode",
			},
		},
		{
			name:     "Release group that looks like an episode",
			filename: "Horns.2013.1080p.BluRay.DTS.x264-E76.mkv",
			want: ParsedMedia{
				Title:     "Horns",
				Year:      2013,
				MediaType: "movie",
				Quality:   "1080p",
				Codec:     "X264",
			},
		},
		// Series titles and episode titles without release tags
		{
			name:     "ViE tag before SxxExx",
			filename: "Fated.Hearts.2025.ViE.S01E09.1080p.WEB-DL-ANDY.mkv",
			want: ParsedMedia{
				Title:     "Fated Hearts",
				Year:      2025,
				Season:    1,
				Episode:   9,
				MediaType: "episode",
				Quality:   "1080p",
			},
		},
		{
			name:     "AKA series name",
			filename: "My Lucky Star 2007 aka Soi Day Chuyen Dinh Menh 2007 S01E02 ViE 1080p WEB-DL AAC x264-nhl.mkv",
			want: ParsedMedia{
				Title:     "My Lucky Star",
				AltTitle:  "Soi Day Chuyen Dinh Menh",
				Year:      2007,
				Season:    1,
				Episode:   2,
				MediaType: "episode",
				Quality:   "1080p",
				Codec:     "X264",
			},
		},
		{
			name:     "Year after the episode title",
			filename: "Love.in.Pavilion.S01E36.End.2025.ViE.1080p.WEB-DL.mkv",
			want: ParsedMedia{
				Title:        "Love in Pavilion",
				EpisodeTitle: "End",
				Season:       1,
				Episode:      36,
				MediaType:    "episode",
				Quality:      "1080p",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Parse(tt.filename)

			if got.Title != tt.want.Title {
				t.Errorf("Title = %q, want %q", got.Title, tt.want.Title)
			}
			if got.AltTitle != tt.want.AltTitle {
				t.Errorf("AltTitle = %q, want %q", got.AltTitle, tt.want.AltTitle)
			}
			if got.EpisodeTitle != tt.want.EpisodeTitle {
				t.Errorf("EpisodeTitle = %q, want %q", got.EpisodeTitle, tt.want.EpisodeTitle)
			}
			if got.Year != tt.want.Year {
				t.Errorf("Year = %d, want %d", got.Year, tt.want.Year)
			}
			if got.Season != tt.want.Season {
				t.Errorf("Season = %d, want %d", got.Season, tt.want.Season)
			}
			if got.Episode != tt.want.Episode {
				t.Errorf("Episode = %d, want %d", got.Episode, tt.want.Episode)
			}
			if got.MediaType != tt.want.MediaType {
				t.Errorf("MediaType = %q, want %q", got.MediaType, tt.want.MediaType)
			}
			if got.Quality != tt.want.Quality {
				t.Errorf("Quality = %q, want %q", got.Quality, tt.want.Quality)
			}
			if got.Codec != tt.want.Codec {
				t.Errorf("Codec = %q, want %q", got.Codec, tt.want.Codec)
			}
			if got.ReleaseGroup != tt.want.ReleaseGroup {
				t.Errorf("ReleaseGroup = %q, want %q", got.ReleaseGroup, tt.want.ReleaseGroup)
			}
		})
	}
}

func TestParseWithParents(t *testing.T) {
	tests := []struct {
		name       string
		path       string
		wantType   string
		wantSeason int
	}{
		{
			name:       "Series from parent folder",
			path:       "/media/TV Shows/Game of Thrones/Season 1/episode.mkv",
			wantType:   "episode",
			wantSeason: 1,
		},
		{
			name:       "Series from parent folder Season 05",
			path:       "/media/TV/Breaking Bad/Season 05/Episode.mkv",
			wantType:   "episode",
			wantSeason: 5,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ParseWithParents(tt.path)
			if got.MediaType != tt.wantType {
				t.Errorf("MediaType = %q, want %q", got.MediaType, tt.wantType)
			}
			if got.Season != tt.wantSeason {
				t.Errorf("Season = %d, want %d", got.Season, tt.wantSeason)
			}
		})
	}
}

func TestIsMultiEpisode(t *testing.T) {
	tests := []struct {
		name string
		p    ParsedMedia
		want bool
	}{
		{
			name: "Single episode",
			p:    ParsedMedia{Episode: 1, EndEpisode: 0},
			want: false,
		},
		{
			name: "Multi episode",
			p:    ParsedMedia{Episode: 1, EndEpisode: 3},
			want: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.p.IsMultiEpisode(); got != tt.want {
				t.Errorf("IsMultiEpisode() = %v, want %v", got, tt.want)
			}
		})
	}
}
