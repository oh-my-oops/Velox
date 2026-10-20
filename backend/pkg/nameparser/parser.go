package nameparser

import (
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// ParsedMedia represents the result of parsing a filename
type ParsedMedia struct {
	Title           string `json:"title"`
	UnstrippedTitle string `json:"unstripped_title,omitempty"` // The title without number prefix stripping
	AltTitle        string `json:"alt_title,omitempty"`        // Name to search when Title finds nothing ("X aka Y", "1.Title")
	EpisodeTitle    string `json:"episode_title,omitempty"`    // Episode name (part after SxxExx)
	Year            int    `json:"year"`
	Season          int    `json:"season"`      // -1 if not a series
	Episode         int    `json:"episode"`     // -1 if not a series
	EndEpisode      int    `json:"end_episode"` // For multi-episode files, -1 otherwise
	MediaType       string `json:"media_type"`  // "movie" | "episode"
	Quality         string `json:"quality"`     // "1080p", "4K", etc.
	Codec           string `json:"codec"`       // "x264", "x265", "HEVC"
	ReleaseGroup    string `json:"release_group"`
}

var (
	// Patterns for series detection
	seasonEpisodePattern  = regexp.MustCompile(`[Ss](\d{1,2})[Ee](\d{1,4})(?:[-Ee]?(\d{1,4}))?`)
	seasonEpisodePattern2 = regexp.MustCompile(`(\d{1,2})[xX](\d{1,4})(?:[-]?(\d{1,4}))?`)
	seasonOnlyPattern     = regexp.MustCompile(`[Ss]eason\s*(\d{1,2})`)
	episodeOnlyPattern    = regexp.MustCompile(`[Ee]pisode\s*(\d{1,4})`)
	animeEpisodePattern   = regexp.MustCompile(`\s+-\s+(?:[Tt]ập\s*|[Ee]p(?:isode)?\s*)?(\d{1,4})(?:\s|\[|\(|$)`)
	// Episode marker without a season: "Wild.China.E03.Tibet", "Show.2021.Ep004", "Show.2014.Tap29", "Show Tập 10"
	bareEpisodePattern = regexp.MustCompile(`(?i)(?:^|[\s._-])(?:Ep?|Tập ?|Tap)(\d{2,4})(?:[\s._\-(\[]|$)`)

	// Year pattern — matches (2000) or standalone 2000
	yearPattern       = regexp.MustCompile(`\(?(19\d{2}|20\d{2})\)?`)
	yearStrictPattern = regexp.MustCompile(`\b(19\d{2}|20\d{2})\b`)

	// Quality patterns
	qualityPattern = regexp.MustCompile(`(?i)\b(4K|2160p|1080p|1080i|720p|480p|360p|240p)\b`)

	// Codec patterns
	codecPattern = regexp.MustCompile(`(?i)\b(x264|x265|HEVC|AVC|h\.?264|h\.?265|VP9|AV1|MPEG[24])\b`)

	// Release group pattern (usually at end in brackets/parens, or prefix for anime)
	releaseGroupPattern       = regexp.MustCompile(`[-\s]*[\[\(]([^\]\)]+)[\]\)]$`)
	releaseGroupPrefixPattern = regexp.MustCompile(`^\[([^\]]+)\]\s*`)
	subtitleTagPattern        = regexp.MustCompile(`(?i)\b(vietsub|sub\s*viet|sub\s*eng|thuyết\s*minh|thuyet\s*minh|lồng\s*tiếng|long\s*tieng)\b`)

	// Junk words — source/encoding tags commonly found in release filenames
	junkPattern = regexp.MustCompile(`(?i)\b(AMZN|NF|DSNP|HMAX|ATVP|PCOK|PMTP|WEB[-.]?DL|WEBRip|BluRay|BDRip|BRRip|HDRip|DVDRip|REMUX|UHD|PROPER|REPACK|INTERNAL|DTS|DDP?5\.?1|AAC|EAC3|AC3|FLAC|ATMOS|10bit|8bit|HDR|HDR10|DV|DoVi|SDR|Hybrid)\b`)

	// Release tags that end a title even before the year: Vietnamese release tags (case-sensitive,
	// so the French "Vie" stays) and edition names. "Batman Forever ViE 1995", "Avatar Extended Collectors Edition 2010"
	releaseTagPattern = regexp.MustCompile(`\b(?:ViE|SubViE|mHD)\b|(?i:\b(?:Extended|Ext Edt|Unrated|(?:Special|Collectors?|Anniversary|International|Ultimate) Edition|Directors? Cut)\b)`)

	// "Yip Man AKA Ip Man", "Cheeky aka Trasgredire"
	akaPattern = regexp.MustCompile(`(?i)\s+aka\s+`)

	// "1.Harry.Potter..." — a collection index, but "2.Guns" and "21.Jump.Street" are titles
	indexPrefixPattern = regexp.MustCompile(`^(\d{1,2})\.[^\d\s.]`)

	// Separators to split title
	separatorPattern = regexp.MustCompile(`[._]+`)

	// Extra whitespace
	multiSpacePattern = regexp.MustCompile(`\s+`)

	// Empty parentheses/brackets
	emptyBracketsPattern = regexp.MustCompile(`[\(\[]\s*[\)\]]`)

	// Leading parenthesized/bracketed tags that are not part of the title
	// e.g. "(Sub Viet)", "[Vietsub]", "(Sub Eng)", "(Thuyết Minh)", "(Lồng Tiếng)"
	leadingTagPattern = regexp.MustCompile(`^(?:[\(\[][^\)\]]*[\)\]]\s*)+`)

	// Leading number pattern for collections (e.g. "01 - The Matrix", "01. The Fast and The Furious")
	// Safely matches:
	// 1) Zero-padded prefixes like "01 ", "02. ", "03 - "
	// 2) Non-zero-padded but explicitly punctuated like "1. ", "2 - ", "123. "
	leadingNumberPattern = regexp.MustCompile(`^(?:0\d{1,2}\s*[-.]*\s+|\d{1,3}\s*[-.]+\s+)`)
)

// Parse extracts metadata from a filename
func Parse(filename string) ParsedMedia {
	result := ParsedMedia{
		Year:       0,
		Season:     0,
		Episode:    0,
		EndEpisode: 0,
		MediaType:  "movie",
	}

	// Get basename and strip common media extensions safely
	base := filepath.Base(filename)
	extPattern := regexp.MustCompile(`(?i)\.(mp4|mkv|avi|mov|wmv|flv|webm|xvid|divx|rmvb|m4v|iso|ts|m2ts|vob)$`)
	base = extPattern.ReplaceAllString(base, "")

	// Extract quality and codec from the full string first (before release group removal)
	if match := qualityPattern.FindStringSubmatch(base); match != nil {
		result.Quality = match[1]
		if strings.EqualFold(result.Quality, "4k") {
			result.Quality = "4K"
		}
	}
	if match := codecPattern.FindStringSubmatch(base); match != nil {
		result.Codec = strings.ToUpper(strings.ReplaceAll(match[1], ".", ""))
	}

	// Try prefix group (Anime style) first, like "[SubsPlease] Title.mkv"
	if match := releaseGroupPrefixPattern.FindStringSubmatch(base); match != nil {
		group := match[1]
		if subtitleTagPattern.MatchString(group) {
			base = releaseGroupPrefixPattern.ReplaceAllString(base, "")
		} else if !qualityPattern.MatchString(group) && !codecPattern.MatchString(group) && !junkPattern.MatchString(group) {
			result.ReleaseGroup = group
			base = releaseGroupPrefixPattern.ReplaceAllString(base, "")
		}
	}

	// Try extracting release group (typically at the end)
	if match := releaseGroupPattern.FindStringSubmatch(base); match != nil {
		group := match[1]

		// Prevent treating a 4-digit year as a release group (e.g. "300 (2006)")
		if yearStrictPattern.MatchString(group) && len(strings.TrimSpace(group)) == 4 {
			// Leave it in base so year extraction can find it
		} else {
			// If the "release group" contains quality/codec/junk, it's not a real group name —
			// extract just the last word as group, or skip if it's all junk
			if qualityPattern.MatchString(group) || codecPattern.MatchString(group) || junkPattern.MatchString(group) {
				// Try to find a clean group name (last non-junk word)
				words := strings.Fields(group)
				for i := len(words) - 1; i >= 0; i-- {
					w := words[i]
					if !qualityPattern.MatchString(w) && !codecPattern.MatchString(w) && !junkPattern.MatchString(w) {
						result.ReleaseGroup = w
						break
					}
				}
			} else {
				result.ReleaseGroup = group
			}
			base = releaseGroupPattern.ReplaceAllString(base, "")
		}
	}

	// Look for season/episode patterns — split into before (series title) and after (episode title + junk)
	var beforeSE, afterSE string
	var sePattern *regexp.Regexp

	if loc := seasonEpisodePattern.FindStringIndex(base); loc != nil {
		sePattern = seasonEpisodePattern
		beforeSE = base[:loc[0]]
		afterSE = base[loc[1]:]
		match := seasonEpisodePattern.FindStringSubmatch(base)
		result.MediaType = "episode"
		result.Season, _ = strconv.Atoi(match[1])
		result.Episode, _ = strconv.Atoi(match[2])
		if match[3] != "" {
			result.EndEpisode, _ = strconv.Atoi(match[3])
		}
	} else if loc := findSeasonEpisode2(base); loc != nil {
		sePattern = seasonEpisodePattern2
		beforeSE = base[:loc[0]]
		afterSE = base[loc[1]:]
		result.MediaType = "episode"
		result.Season, _ = strconv.Atoi(base[loc[2]:loc[3]])
		result.Episode, _ = strconv.Atoi(base[loc[4]:loc[5]])
		if loc[6] >= 0 {
			result.EndEpisode, _ = strconv.Atoi(base[loc[6]:loc[7]])
		}
	} else if loc := animeEpisodePattern.FindStringIndex(base); loc != nil {
		sePattern = animeEpisodePattern
		beforeSE = base[:loc[0]]
		afterSE = base[loc[1]:]
		match := animeEpisodePattern.FindStringSubmatch(base)
		result.MediaType = "episode"
		result.Season = 1 // Anime absolute format implies Season 1 usually
		result.Episode, _ = strconv.Atoi(match[1])
	} else if loc := findBareEpisode(base); loc != nil {
		sePattern = bareEpisodePattern
		beforeSE = base[:loc[0]]
		afterSE = base[loc[3]:]
		result.MediaType = "episode"
		result.Season = 1 // No season marker: same as the anime format
		result.Episode, _ = strconv.Atoi(base[loc[2]:loc[3]])
	}

	if result.MediaType == "episode" {
		// "EP23_The Legend of the Condor Heroes 2017": the series name follows the marker
		if sePattern == bareEpisodePattern && strings.TrimSpace(beforeSE) == "" {
			beforeSE, afterSE = afterSE, ""
		}

		// Series title
		result.Title = cleanSeriesTitle(beforeSE, true)
		result.UnstrippedTitle = cleanSeriesTitle(beforeSE, false)

		// Episode title = part after SxxExx, before quality/codec junk
		result.EpisodeTitle = extractEpisodeTitle(afterSE)

		// Extract year from the before part
		if match := yearStrictPattern.FindStringSubmatch(beforeSE); match != nil {
			result.Year, _ = strconv.Atoi(match[1])
		}
	} else {
		// Movie: title is everything before the release year or quality/codec/release tags
		result.Title, result.Year = cleanMovieTitle(base, true)
		result.UnstrippedTitle, _ = cleanMovieTitle(base, false)
	}

	// "Yip Man AKA Ip Man": search the first name, keep the other one as a fallback
	result.Title, result.AltTitle = splitAKA(result.Title)
	result.UnstrippedTitle, _ = splitAKA(result.UnstrippedTitle)

	// "1.Harry.Potter..." keeps the number in Title (it may be part of the title, as in "2.Guns")
	// and offers the title without it as the fallback
	if m := indexPrefixPattern.FindStringSubmatch(base); m != nil && result.AltTitle == "" {
		if alt, ok := strings.CutPrefix(result.Title, m[1]+" "); ok {
			result.AltTitle = alt
		}
	}

	return result
}

// findSeasonEpisode2 returns the submatch indexes of the first "1x01" marker that is not
// part of a number: "DD5.1x264" is an audio layout and a codec, "1920x1080" a resolution.
func findSeasonEpisode2(s string) []int {
	digit := func(i int) bool { return i >= 0 && s[i] >= '0' && s[i] <= '9' }
	for _, loc := range seasonEpisodePattern2.FindAllStringSubmatchIndex(s, -1) {
		i := loc[0]
		if digit(i-1) || (i > 1 && s[i-1] == '.' && digit(i-2)) {
			continue
		}
		return loc
	}
	return nil
}

// findBareEpisode returns the submatch indexes of the first episode marker without a season,
// skipping a release group that looks like one ("1080p.BluRay.x264-E76").
func findBareEpisode(s string) []int {
	for _, loc := range bareEpisodePattern.FindAllStringSubmatchIndex(s, -1) {
		if s[loc[0]] == '-' && firstIndex(s[:loc[0]], qualityPattern, codecPattern) < loc[0] {
			continue
		}
		return loc
	}
	return nil
}

// splitAKA splits "Yip Man AKA Ip Man" into the first name and the other one.
func splitAKA(title string) (string, string) {
	parts := akaPattern.Split(title, 2)
	if len(parts) == 2 && parts[0] != "" && parts[1] != "" {
		return parts[0], parts[1]
	}
	return title, ""
}

// firstIndex returns where the earliest match of any pattern starts, or len(s).
func firstIndex(s string, patterns ...*regexp.Regexp) int {
	cutPos := len(s)
	for _, pat := range patterns {
		if loc := pat.FindStringIndex(s); loc != nil && loc[0] < cutPos {
			cutPos = loc[0]
		}
	}
	return cutPos
}

// ParseWithParents parses filename with parent folder context (for series)
func ParseWithParents(filePath string) ParsedMedia {
	result := Parse(filePath)

	// If not detected as episode but parent folder suggests series structure
	if result.MediaType == "movie" {
		dir := filepath.Dir(filePath)
		parent := filepath.Base(dir)

		// Check if parent folder has season info
		if match := seasonOnlyPattern.FindStringSubmatch(parent); match != nil {
			result.MediaType = "episode"
			result.Season, _ = strconv.Atoi(match[1])
		}
	}

	return result
}

// cleanSeriesTitle extracts a clean series name from the part before SxxExx.
// E.g. "Malcolm in the Middle (2000) - " → "Malcolm in the Middle"
func cleanSeriesTitle(s string, stripNumberPrefix bool) string {
	// Replace file separators (dots, underscores) with spaces
	s = separatorPattern.ReplaceAllString(s, " ")

	// Strip leading parenthesized/bracketed tags: (Sub Viet), [Vietsub], etc.
	s = leadingTagPattern.ReplaceAllString(s, "")

	if stripNumberPrefix {
		// Strip leading collection/sequencing numbers
		s = leadingNumberPattern.ReplaceAllString(s, "")
	}

	// Cut at the first quality or release tag: "Fated Hearts 2025 ViE" → "Fated Hearts 2025"
	s = s[:firstIndex(s, qualityPattern, releaseTagPattern)]

	// Remove year with optional parens: (2000) or 2000
	s = yearPattern.ReplaceAllString(s, "")

	// Remove empty brackets
	s = emptyBracketsPattern.ReplaceAllString(s, "")

	// Remove trailing dashes/whitespace
	s = strings.TrimRight(s, " -–—")
	s = strings.TrimSpace(s)
	s = multiSpacePattern.ReplaceAllString(s, " ")
	return s
}

// extractEpisodeTitle extracts episode name from after SxxExx.
// Input like " - Pilot (1080p AMZN WEB-DL x265" → "Pilot"
func extractEpisodeTitle(s string) string {
	// Replace file separators
	s = separatorPattern.ReplaceAllString(s, " ")

	// Strip leading dashes/whitespace
	s = strings.TrimLeft(s, " -–—")

	// Remove everything from the first quality/codec/junk/release tag or year onward
	s = s[:firstIndex(s, qualityPattern, codecPattern, junkPattern, releaseTagPattern, yearStrictPattern)]

	// Remove any remaining parenthesized content (leftover source tags)
	s = regexp.MustCompile(`\([^)]*\)`).ReplaceAllString(s, "")
	s = emptyBracketsPattern.ReplaceAllString(s, "")

	s = strings.TrimRight(s, " -–—")
	s = strings.TrimSpace(s)
	s = multiSpacePattern.ReplaceAllString(s, " ")
	return s
}

// cleanMovieTitle extracts the movie title and release year. The title ends at the release
// year or at the first quality/codec/release tag. The release year is the last year that
// follows some title text, so titles may start with a year: "1917 2019" → "1917" (2019).
func cleanMovieTitle(base string, stripNumberPrefix bool) (string, int) {
	s := separatorPattern.ReplaceAllString(base, " ")

	// Strip leading parenthesized/bracketed tags: (Sub Viet), [Vietsub], etc.
	s = leadingTagPattern.ReplaceAllString(s, "")

	if stripNumberPrefix {
		// Strip leading collection/sequencing numbers
		s = leadingNumberPattern.ReplaceAllString(s, "")
	}

	head := s[:firstIndex(s, qualityPattern, codecPattern, releaseTagPattern)]
	years := yearStrictPattern.FindAllStringSubmatchIndex(head, -1)
	pick := -1
	for i := len(years) - 1; i >= 0; i-- {
		if strings.TrimSpace(head[:years[i][0]]) != "" {
			pick = i
			break
		}
	}

	title, year := "", 0
	if pick >= 0 {
		year, _ = strconv.Atoi(head[years[pick][2]:years[pick][3]])
		title = head[:years[pick][0]]
		// "2008.WALL-E.2008": a leading copy of the release year is not part of the title
		if rest, ok := strings.CutPrefix(title, strconv.Itoa(year)+" "); ok && strings.TrimSpace(rest) != "" {
			title = rest
		}
	} else {
		// No year after the title: cut at the junk words too, and take the year
		// from the tags ("Rango ViE 2011 Extended")
		title = head[:firstIndex(head, junkPattern)]
		if match := yearStrictPattern.FindStringSubmatch(s[len(head):]); match != nil {
			year, _ = strconv.Atoi(match[1])
		}
	}

	title = emptyBracketsPattern.ReplaceAllString(title, "")
	title = strings.TrimRight(title, " -–—(")
	title = strings.TrimSpace(title)
	title = multiSpacePattern.ReplaceAllString(title, " ")
	return title, year
}

// IsMultiEpisode returns true if this is a multi-episode file
func (p ParsedMedia) IsMultiEpisode() bool {
	return p.EndEpisode > p.Episode && p.EndEpisode > 0
}
