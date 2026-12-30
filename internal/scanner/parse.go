// Package scanner walks library folders, parses release-style filenames and
// caches compressed artwork + technical metadata in SQLite.
package scanner

import (
	"fmt"
	"hash/fnv"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

var videoExtensions = map[string]struct{}{
	".mkv": {}, ".mp4": {}, ".m4v": {}, ".avi": {}, ".mov": {}, ".webm": {},
	".ts": {}, ".m2ts": {}, ".mts": {}, ".mpg": {}, ".mpeg": {}, ".wmv": {},
	".flv": {}, ".ogv": {}, ".ogm": {}, ".3gp": {}, ".vob": {}, ".divx": {},
}

// IsVideoFile reports whether name has a supported video extension.
func IsVideoFile(name string) bool {
	_, ok := videoExtensions[strings.ToLower(filepath.Ext(name))]
	return ok
}

// Parsed is the metadata inferred from a path before ffprobe runs.
type Parsed struct {
	Kind        string
	Title       string
	SortTitle   string
	Year        int
	Season      *int
	Episode     *int
	SeriesTitle string
	SeriesKey   string
}

var (
	bracketGroupRe = regexp.MustCompile(`\s*[\(\[][^\)\]]*[\)\]]`)
	yearTokenRe    = regexp.MustCompile(`(?:19|20)\d{2}`)
	bracketYearRe  = regexp.MustCompile(`[\(\[]\s*((?:19|20)\d{2})\s*[\)\]]`)

	// S01E02, S01.E02, S01 E02, 1x02 and multi-episode suffixes like E03.
	episodeSERe = regexp.MustCompile(`(?i)(?:^|[\s\-\[\(])(?:s(\d{1,2})[\s\-]?e(\d{1,3})|(\d{1,2})x(\d{2,3}))(?:e\d{1,3})*(?:[\s\-\]\)]|$)`)
	// "Season 1 Episode 2" fallback.
	episodeWordRe = regexp.MustCompile(`(?i)(?:^|[\s\-])season[\s\-]*(\d{1,2})[\s\-]*episode[\s\-]*(\d{1,3})(?:[\s\-]|$)`)

	// Release tags that are safe to strip from the end of a title without a year.
	suffixTagRe = regexp.MustCompile(`(?i)(?:[\s\-]+(?:2160p|1440p|1080p|1080i|720p|576p|480p|4k|uhd|bluray|blu-ray|bdrip|brrip|webrip|web-dl|webdl|hdtv|dvdrip|hdrip|remux|x264|x265|h\.?264|h\.?265|hevc|avc|xvid|divx|10bit|8bit|hdr10\+?|hdr|dovi|proper|repack|amzn|nf|dsnp|hmax|atvp))+$`)
	// Aggressive tags for text after a year or episode marker.
	tailTagRe    = regexp.MustCompile(`(?i)(?:[\s\-]+(?:2160p|1440p|1080p|1080i|720p|576p|480p|4k|uhd|bluray|blu-ray|bdrip|brrip|webrip|web-dl|webdl|web|hdtv|dvdrip|hdrip|remux|x264|x265|h\.?264|h\.?265|hevc|avc|xvid|divx|10bit|8bit|hdr10\+?|hdr|dovi|dolby vision|proper|repack|extended|unrated|remastered|directors cut|director's cut|multi|dual audio|dual|latino|castellano|spanish|english|subs|sub|spa|eng|vose|vo|imax|amzn|nf|dsnp|hmax|atvp|aac\d*|ac3|eac3|dts(?:-hd)?|truehd|atmos|flac|mp3|opus|\d+ch))+$`)
	trailingEpRe = regexp.MustCompile(`(?i)^e\d{1,3}[\s\-]*`)
	// First release tag found after an episode title marks the end of the title.
	tailCutRe    = regexp.MustCompile(`(?i)(?:^|[\s\-]+)(?:2160p|1440p|1080p|1080i|720p|576p|480p|4k|uhd|bluray|blu-ray|bdrip|brrip|webrip|web-dl|webdl|hdtv|dvdrip|hdrip|remux|x264|x265|h\.?264|h\.?265|hevc|avc|xvid|divx|10bit|8bit|hdr10\+?|hdr|dovi|ddp\d*(?:[\s.]\d+)?|aac\d*|ac3|eac3|dts(?:[\s\-]?hd)?|truehd|atmos|flac|opus|amzn|nf|dsnp|hmax|atvp)(?:[\s\-]|$)`)
	genericDirRe = regexp.MustCompile(`(?i)^(season[\s._-]*\d+|temporada[\s._-]*\d+|specials?|especiales|disc[\s._-]*\d+|disk[\s._-]*\d+|extras|featurettes|series|shows|tv|tv shows|peliculas|películas|movies|films)$`)
	articleRe    = regexp.MustCompile(`(?i)^(the|a|an|el|la|los|las|un|una|unos|unas|le|les)\s+`)
)

// ParseFile infers library kind, title, year and episode data. libraryName is
// used as a fallback series title for flat folder structures.
func ParseFile(relPath, name, libraryName, libraryType string) Parsed {
	base := strings.TrimSuffix(name, filepath.Ext(name))
	switch libraryType {
	case "movies":
		title, year := parseTitleYear(base)
		if title == "" {
			title = strings.TrimSpace(base)
		}
		return Parsed{Kind: "movie", Title: title, SortTitle: SortTitle(title), Year: year}
	case "series":
		return parseEpisode(relPath, base, libraryName)
	default:
		title, year := parseTitleYear(base)
		if title == "" {
			title = strings.TrimSpace(base)
		}
		return Parsed{Kind: "other", Title: title, SortTitle: SortTitle(title), Year: year}
	}
}

func parseEpisode(relPath, base, libraryName string) Parsed {
	norm := normalizeSeparators(base)
	prefixRaw, season, episode, tail, found := splitEpisodeMarker(norm)

	folderTitle, folderYear, hasFolder := seriesFolder(relPath, libraryName)

	seriesTitle := folderTitle
	year := folderYear
	if prefixRaw != "" {
		prefixTitle, prefixYear := parseTitleYear(strings.TrimSpace(prefixRaw))
		if seriesTitle == "" {
			seriesTitle = prefixTitle
		}
		if year == 0 {
			year = prefixYear
		}
	}
	if seriesTitle == "" {
		seriesTitle = strings.TrimSpace(libraryName)
	}
	if seriesTitle == "" {
		seriesTitle = "Serie"
	}
	key := seriesKey(seriesTitle, year)

	if !found {
		title, fileYear := parseTitleYear(base)
		if title == "" {
			title = strings.TrimSpace(base)
		}
		if !hasFolder && year == 0 {
			year = fileYear
			key = seriesKey(seriesTitle, year)
		}
		return Parsed{
			Kind:        "episode",
			Title:       title,
			SortTitle:   SortTitle(seriesTitle) + " " + SortTitle(title),
			Year:        year,
			SeriesTitle: seriesTitle,
			SeriesKey:   key,
		}
	}

	epTitle := cleanTail(tail)
	if epTitle == "" {
		if episode != nil && *episode > 0 {
			epTitle = fmt.Sprintf("Episodio %d", *episode)
		} else {
			epTitle = "Especial"
		}
	}
	s := season
	e := episode
	sort := SortTitle(seriesTitle)
	if s != nil && e != nil {
		sort = fmt.Sprintf("%s s%02d e%03d", sort, *s, *e)
	}
	return Parsed{
		Kind:        "episode",
		Title:       epTitle,
		SortTitle:   sort,
		Year:        year,
		Season:      s,
		Episode:     e,
		SeriesTitle: seriesTitle,
		SeriesKey:   key,
	}
}

// splitEpisodeMarker returns the series-name prefix, season/episode numbers
// and episode-title tail around the first episode marker found.
func splitEpisodeMarker(norm string) (prefix string, season, episode *int, tail string, found bool) {
	if loc := episodeSERe.FindStringSubmatchIndex(norm); loc != nil {
		prefix = norm[:loc[0]]
		tail = norm[loc[1]:]
		if loc[2] >= 0 { // SxxEyy
			s, _ := strconv.Atoi(norm[loc[2]:loc[3]])
			e, _ := strconv.Atoi(norm[loc[4]:loc[5]])
			return prefix, &s, &e, tail, true
		}
		s, _ := strconv.Atoi(norm[loc[6]:loc[7]])
		e, _ := strconv.Atoi(norm[loc[8]:loc[9]])
		return prefix, &s, &e, tail, true
	}
	if loc := episodeWordRe.FindStringSubmatchIndex(norm); loc != nil {
		prefix = norm[:loc[0]]
		tail = norm[loc[1]:]
		s, _ := strconv.Atoi(norm[loc[2]:loc[3]])
		e, _ := strconv.Atoi(norm[loc[4]:loc[5]])
		return prefix, &s, &e, tail, true
	}
	return norm, nil, nil, "", false
}

func cleanTail(tail string) string {
	t := normalizeSeparators(tail)
	t = bracketGroupRe.ReplaceAllString(t, " ")
	t = cleanSpaces(t)
	t = strings.Trim(t, " -–—._:;")
	t = trailingEpRe.ReplaceAllString(t, "")
	if loc := tailCutRe.FindStringIndex(t); loc != nil {
		t = strings.Trim(t[:loc[0]], " -–—._:;")
	}
	for {
		next := strings.TrimSpace(tailTagRe.ReplaceAllString(t, ""))
		next = strings.Trim(next, " -–—._:;")
		if next == t {
			break
		}
		t = next
	}
	t = cleanSpaces(t)
	t = strings.Trim(t, " -–—._:;")
	return t
}

// parseTitleYear extracts a clean title and a plausible release year.
func parseTitleYear(raw string) (title string, year int) {
	s := normalizeSeparators(raw)

	// 1) A year in parentheses/brackets is the strongest signal.
	brackets := bracketYearRe.FindAllStringSubmatchIndex(s, -1)
	for i := len(brackets) - 1; i >= 0; i-- {
		loc := brackets[i]
		y, _ := strconv.Atoi(s[loc[2]:loc[3]])
		if y > time.Now().Year()+1 {
			continue
		}
		prefix := strings.TrimSpace(s[:loc[0]])
		prefix = simplifyPrefix(prefix)
		if prefix != "" {
			return prefix, y
		}
	}

	// 2) Otherwise pick the last standalone year with some title before it.
	locs := findAllYearTokens(s)
	for i := len(locs) - 1; i >= 0; i-- {
		loc := locs[i]
		y, _ := strconv.Atoi(s[loc[0]:loc[1]])
		if y > time.Now().Year()+1 {
			continue
		}
		prefix := simplifyPrefix(s[:loc[0]])
		if prefix != "" {
			return prefix, y
		}
	}

	// 3) No usable year: clean the whole name conservatively.
	s = simplifyPrefix(s)
	for {
		next := strings.TrimSpace(suffixTagRe.ReplaceAllString(s, ""))
		next = strings.Trim(next, " -–—._")
		if next == s {
			break
		}
		s = next
	}
	s = cleanSpaces(s)
	s = strings.Trim(s, " -–—._")
	return s, 0
}

func findAllYearTokens(s string) [][]int {
	var out [][]int
	for _, loc := range yearTokenRe.FindAllStringIndex(s, -1) {
		beforeOK := loc[0] == 0
		if !beforeOK {
			r, _ := utf8.DecodeLastRuneInString(s[:loc[0]])
			beforeOK = !unicode.IsLetter(r) && !unicode.IsDigit(r)
		}
		afterOK := loc[1] == len(s)
		if !afterOK {
			r, _ := utf8.DecodeRuneInString(s[loc[1]:])
			afterOK = !unicode.IsLetter(r) && !unicode.IsDigit(r)
		}
		if beforeOK && afterOK {
			out = append(out, loc)
		}
	}
	return out
}

func simplifyPrefix(prefix string) string {
	prefix = bracketGroupRe.ReplaceAllString(prefix, " ")
	prefix = cleanSpaces(prefix)
	prefix = strings.Trim(prefix, " -–—._:;,")
	return prefix
}

// seriesFolder finds the show folder under the library root and ignores
// generic folders such as "Season 01".
func seriesFolder(relPath, libraryName string) (title string, year int, ok bool) {
	slashed := filepath.ToSlash(relPath)
	parts := strings.Split(slashed, "/")
	if len(parts) < 2 {
		return "", 0, false
	}
	for _, dir := range parts[:len(parts)-1] {
		dir = strings.TrimSpace(dir)
		if dir == "" || dir == "." || strings.HasPrefix(dir, ".") || genericDirRe.MatchString(dir) {
			continue
		}
		t, y := parseTitleYear(dir)
		if t == "" {
			t = cleanSpaces(normalizeSeparators(dir))
		}
		if t != "" {
			return t, y, true
		}
	}
	return "", 0, false
}

func seriesKey(title string, year int) string {
	key := Slugify(title)
	if year > 0 {
		key = fmt.Sprintf("%s-%d", key, year)
	}
	return key
}

func normalizeSeparators(s string) string {
	s = strings.ReplaceAll(s, "_", " ")
	s = strings.ReplaceAll(s, ".", " ")
	return cleanSpaces(s)
}

func cleanSpaces(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

var accentReplacer = strings.NewReplacer(
	"á", "a", "à", "a", "ä", "a", "â", "a", "ã", "a", "å", "a",
	"é", "e", "è", "e", "ë", "e", "ê", "e",
	"í", "i", "ì", "i", "ï", "i", "î", "i",
	"ó", "o", "ò", "o", "ö", "o", "ô", "o", "õ", "o",
	"ú", "u", "ù", "u", "ü", "u", "û", "u",
	"ñ", "n", "ç", "c", "ý", "y", "ÿ", "y",
)

// Slugify creates URL-safe keys while keeping non-Latin letters.
func Slugify(s string) string {
	s = strings.ToLower(accentReplacer.Replace(strings.ToLower(s)))
	var b strings.Builder
	dash := false
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
			dash = false
		} else if !dash && b.Len() > 0 {
			b.WriteByte('-')
			dash = true
		}
	}
	out := strings.Trim(b.String(), "-")
	if out == "" {
		h := fnv.New32a()
		_, _ = h.Write([]byte(s))
		out = fmt.Sprintf("item-%08x", h.Sum32())
	}
	return out
}

// SortTitle normalizes case, accents and leading articles for alphabetical sorting.
func SortTitle(s string) string {
	t := strings.ToLower(accentReplacer.Replace(strings.ToLower(cleanSpaces(s))))
	if trimmed := articleRe.ReplaceAllString(t, ""); strings.TrimSpace(trimmed) != "" {
		t = trimmed
	}
	return strings.TrimSpace(t)
}
