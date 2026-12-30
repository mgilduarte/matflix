package scanner

import "testing"

func intVal(p *int) int {
	if p == nil {
		return -1
	}
	return *p
}

func TestParseFileMovies(t *testing.T) {
	tests := []struct {
		name string
		file string
		want string
		year int
		sort string
	}{
		{file: "The.Matrix.1999.1080p.BluRay.x264-GROUP.mkv", want: "The Matrix", year: 1999, sort: "matrix"},
		{file: "Dune.Part.Two.2024.2160p.WEB-DL.HDR.mkv", want: "Dune Part Two", year: 2024, sort: "dune part two"},
		{file: "1917.2019.1080p.BluRay.mkv", want: "1917", year: 2019, sort: "1917"},
		{file: "1917.mkv", want: "1917", year: 0, sort: "1917"},
		{file: "Blade.Runner.2049.2017.1080p.mkv", want: "Blade Runner 2049", year: 2017, sort: "blade runner 2049"},
		{file: "Charlotte's.Web.2006.1080p.mkv", want: "Charlotte's Web", year: 2006, sort: "charlotte's web"},
		{file: "Amelie (2001) [1080p].mkv", want: "Amelie", year: 2001, sort: "amelie"},
		{file: "El.Señor.de.los.Anillos.2001.Extended.mkv", want: "El Señor de los Anillos", year: 2001, sort: "senor de los anillos"},
		{file: "Movie.Without.Year.1080p.BluRay.x264.mkv", want: "Movie Without Year", year: 0, sort: "movie without year"},
		{file: "2001.A.Space.Odyssey.1968.1080p.mkv", want: "2001 A Space Odyssey", year: 1968, sort: "2001 a space odyssey"},
		{file: "The.Godfather.1972.PROPER.REMASTERED.1080p.BluRay.x264.mkv", want: "The Godfather", year: 1972, sort: "godfather"},
	}
	for _, tc := range tests {
		got := ParseFile(tc.file, tc.file, "Películas", "movies")
		if got.Kind != "movie" || got.Title != tc.want || got.Year != tc.year || got.SortTitle != tc.sort {
			t.Errorf("%s => %+v, want title=%q year=%d sort=%q", tc.file, got, tc.want, tc.year, tc.sort)
		}
	}
}

func TestParseFileSeries(t *testing.T) {
	tests := []struct {
		name         string
		rel          string
		lib          string
		episodeTitle string
		series       string
		key          string
		year         int
		season       int
		episode      int
	}{
		{
			name: "standard", rel: "Breaking Bad (2008)/Season 01/Breaking.Bad.S01E01.Pilot.1080p.BluRay.x264-GRP.mkv", lib: "Series",
			episodeTitle: "Pilot", series: "Breaking Bad", key: "breaking-bad-2008", year: 2008, season: 1, episode: 1,
		},
		{
			name: "no year folder", rel: "Dark/Season 01/Dark.S01E01.Secrets.1080p.mkv", lib: "Series",
			episodeTitle: "Secrets", series: "Dark", key: "dark", season: 1, episode: 1,
		},
		{
			name: "release noise", rel: "Mr. Robot (2015)/Season 1/Mr.Robot.S01E01.eps1.0_hellofriend.mov.1080p.WEB-DL.DDP5.1.H.264-GRP.mkv", lib: "Series",
			episodeTitle: "eps1 0 hellofriend mov", series: "Mr Robot", key: "mr-robot-2015", year: 2015, season: 1, episode: 1,
		},
		{
			name: "flat show", rel: "Show.Name.2020.S02E03.The.Thing.720p.mkv", lib: "Series",
			episodeTitle: "The Thing", series: "Show Name", key: "show-name-2020", year: 2020, season: 2, episode: 3,
		},
		{
			name: "only episode", rel: "Solo Show/Season 1/S01E01.mkv", lib: "Series",
			episodeTitle: "Episodio 1", series: "Solo Show", key: "solo-show", season: 1, episode: 1,
		},
		{
			name: "x pattern", rel: "Show/Season 1/Show - 1x02 - Episode Two.mkv", lib: "Series",
			episodeTitle: "Episode Two", series: "Show", key: "show", season: 1, episode: 2,
		},
		{
			name: "multi episode", rel: "Show/Season 1/Show.S01E01E02.Two.Parts.mkv", lib: "Series",
			episodeTitle: "Two Parts", series: "Show", key: "show", season: 1, episode: 1,
		},
		{
			name: "no episode title", rel: "Show/Season 1/Show.1x02.720p.mkv", lib: "Series",
			episodeTitle: "Episodio 2", series: "Show", key: "show", season: 1, episode: 2,
		},
		{
			name: "word marker", rel: "Show/Season 1/Show Season 1 Episode 4 The Title.mkv", lib: "Series",
			episodeTitle: "The Title", series: "Show", key: "show", season: 1, episode: 4,
		},
		{
			name: "special no marker", rel: "Show/Season 1/Show - Special.mkv", lib: "Series",
			episodeTitle: "Show - Special", series: "Show", key: "show", season: -1, episode: -1,
		},
		{
			name: "library name fallback", rel: "S01E01.mkv", lib: "Mi Serie",
			episodeTitle: "Episodio 1", series: "Mi Serie", key: "mi-serie", season: 1, episode: 1,
		},
	}
	for _, tc := range tests {
		got := ParseFile(tc.rel, baseName(tc.rel), tc.lib, "series")
		if got.Kind != "episode" || got.Title != tc.episodeTitle || got.SeriesTitle != tc.series || got.SeriesKey != tc.key ||
			got.Year != tc.year || intVal(got.Season) != tc.season || intVal(got.Episode) != tc.episode {
			t.Errorf("%s => %+v (season=%d episode=%d), want title=%q series=%q key=%q year=%d S%dE%d",
				tc.name, got, intVal(got.Season), intVal(got.Episode), tc.episodeTitle, tc.series, tc.key, tc.year, tc.season, tc.episode)
		}
	}
}

func baseName(p string) string {
	for i := len(p) - 1; i >= 0; i-- {
		if p[i] == '/' || p[i] == '\\' {
			return p[i+1:]
		}
	}
	return p
}

func TestParseOther(t *testing.T) {
	got := ParseFile("Concierto.2022.1080p.mkv", "Concierto.2022.1080p.mkv", "Otros", "other")
	if got.Kind != "other" || got.Title != "Concierto" || got.Year != 2022 {
		t.Fatalf("unexpected %+v", got)
	}
}
