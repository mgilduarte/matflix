// Package artwork generates lightweight SVG placeholders for media without a
// local or remote poster, so the UI never shows broken images or extra network
// requests. Real posters/backdrops are cached as JPEG blobs in SQLite.
package artwork

import (
	"fmt"
	"hash/fnv"
	"html"
	"strings"
	"unicode"
)

type palette struct {
	from, to, accent string
}

var palettes = []palette{
	{"#3b1d8f", "#0f5c8c", "#f5c451"},
	{"#7a1f4a", "#3a1668", "#ffb86b"},
	{"#0f5132", "#0b3d5c", "#9be564"},
	{"#5b2a12", "#7a1f2b", "#ffd166"},
	{"#1d2b64", "#1b6b93", "#c4b5fd"},
	{"#2d1b4e", "#7c2d5c", "#67e8f9"},
	{"#1f2937", "#111827", "#f472b6"},
	{"#0d4a4a", "#14324f", "#fda4af"},
}

// Placeholder returns an SVG poster (600x900) or backdrop (1600x900) with a
// deterministic gradient derived from the title.
func Placeholder(title, kind string) []byte {
	title = cleanTitle(title)
	if title == "" {
		title = "Sin título"
	}
	h := fnv.New32a()
	_, _ = h.Write([]byte(title + kind))
	p := palettes[int(h.Sum32())%len(palettes)]
	initials := getInitials(title)

	if kind == "backdrop" {
		lines := wrap(title, 34, 2)
		var text strings.Builder
		for i, line := range lines {
			fmt.Fprintf(&text, `<text x="88" y="%d" font-family="Inter, 'Segoe UI', Arial, sans-serif" font-size="64" font-weight="800" fill="#ffffff" letter-spacing="-1">%s</text>`,
				760+i*72, html.EscapeString(line))
		}
		svg := fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 1600 900" width="1600" height="900">
<defs>
  <linearGradient id="g" x1="0" y1="0" x2="1" y2="1"><stop offset="0" stop-color="%s"/><stop offset="1" stop-color="%s"/></linearGradient>
  <radialGradient id="r" cx="78%%" cy="22%%" r="65%%"><stop offset="0" stop-color="%s" stop-opacity=".55"/><stop offset="1" stop-color="%s" stop-opacity="0"/></radialGradient>
  <linearGradient id="fade" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#060810" stop-opacity="0"/><stop offset="1" stop-color="#060810" stop-opacity=".82"/></linearGradient>
</defs>
<rect width="1600" height="900" fill="#090b12"/>
<rect width="1600" height="900" fill="url(#g)"/>
<rect width="1600" height="900" fill="url(#r)"/>
<circle cx="1330" cy="170" r="300" fill="#ffffff" opacity=".07"/>
<circle cx="1180" cy="520" r="150" fill="none" stroke="#ffffff" stroke-opacity=".12" stroke-width="36"/>
<text x="1300" y="360" text-anchor="middle" font-family="Inter, 'Segoe UI', Arial, sans-serif" font-size="230" font-weight="800" fill="#ffffff" opacity=".16">%s</text>
<rect x="0" y="470" width="1600" height="430" fill="url(#fade)"/>
%s
<rect x="88" y="686" width="120" height="8" rx="4" fill="%s"/>
<text x="88" y="838" font-family="Inter, 'Segoe UI', Arial, sans-serif" font-size="22" font-weight="700" fill="#ffffff" opacity=".55" letter-spacing="4">MATFLIX</text>
</svg>`, p.from, p.to, p.accent, p.from, html.EscapeString(initials), text.String(), p.accent)
		return []byte(svg)
	}

	lines := wrap(title, 21, 4)
	var text strings.Builder
	startY := 704 - (len(lines)-1)*26
	for i, line := range lines {
		fmt.Fprintf(&text, `<text x="52" y="%d" font-family="Inter, 'Segoe UI', Arial, sans-serif" font-size="44" font-weight="800" fill="#ffffff" letter-spacing="-0.5">%s</text>`,
			startY+i*52, html.EscapeString(line))
	}
	svg := fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 600 900" width="600" height="900">
<defs>
  <linearGradient id="g" x1="0" y1="0" x2="1" y2="1"><stop offset="0" stop-color="%s"/><stop offset="1" stop-color="%s"/></linearGradient>
  <linearGradient id="fade" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#060810" stop-opacity="0"/><stop offset="1" stop-color="#060810" stop-opacity=".86"/></linearGradient>
  <radialGradient id="r" cx="80%%" cy="10%%" r="75%%"><stop offset="0" stop-color="%s" stop-opacity=".55"/><stop offset="1" stop-color="%s" stop-opacity="0"/></radialGradient>
</defs>
<rect width="600" height="900" fill="#090b12"/>
<rect width="600" height="900" fill="url(#g)"/>
<rect width="600" height="900" fill="url(#r)"/>
<circle cx="510" cy="80" r="210" fill="#ffffff" opacity=".07"/>
<circle cx="64" cy="250" r="150" fill="none" stroke="#ffffff" stroke-opacity=".10" stroke-width="28"/>
<text x="300" y="410" text-anchor="middle" font-family="Inter, 'Segoe UI', Arial, sans-serif" font-size="190" font-weight="800" fill="#ffffff" opacity=".20">%s</text>
<g transform="translate(262 318)"><rect width="76" height="76" rx="22" fill="#ffffff" fill-opacity=".16"/><path d="M31 23 L55 38 L31 53 Z" fill="#ffffff" fill-opacity=".92"/></g>
<rect x="0" y="520" width="600" height="380" fill="url(#fade)"/>
%s
<rect x="52" y="782" width="84" height="6" rx="3" fill="%s"/>
<text x="52" y="838" font-family="Inter, 'Segoe UI', Arial, sans-serif" font-size="18" font-weight="700" fill="#ffffff" opacity=".55" letter-spacing="4">MATFLIX</text>
</svg>`, p.from, p.to, p.accent, p.from, html.EscapeString(initials), text.String(), p.accent)
	return []byte(svg)
}

func cleanTitle(title string) string {
	title = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, title)
	return strings.Join(strings.Fields(title), " ")
}

func getInitials(title string) string {
	words := strings.Fields(title)
	if len(words) == 0 {
		return "M"
	}
	first := []rune(words[0])
	initials := strings.ToUpper(string(first[0]))
	if len(words) > 1 {
		second := []rune(words[1])
		initials += strings.ToUpper(string(second[0]))
	} else if len(first) > 1 {
		initials += strings.ToUpper(string(first[1]))
	}
	return initials
}

// wrap splits text into at most maxLines lines of roughly maxChars runes.
func wrap(text string, maxChars, maxLines int) []string {
	words := strings.Fields(text)
	lines := make([]string, 0, maxLines)
	current := ""
	flush := func() {
		if current != "" {
			lines = append(lines, current)
			current = ""
		}
	}
	for _, word := range words {
		r := []rune(word)
		if len(r) > maxChars {
			// Hard-split very long words (common in release-style filenames).
			if current != "" {
				flush()
			}
			for len(r) > maxChars && len(lines) < maxLines {
				lines = append(lines, string(r[:maxChars]))
				r = r[maxChars:]
			}
			current = string(r)
			continue
		}
		candidate := word
		if current != "" {
			candidate = current + " " + word
		}
		if len([]rune(candidate)) <= maxChars {
			current = candidate
		} else {
			flush()
			current = word
		}
	}
	flush()
	if len(lines) > maxLines {
		lines = lines[:maxLines]
		last := []rune(lines[maxLines-1])
		if len(last) > maxChars-1 {
			last = last[:maxChars-1]
		}
		lines[maxLines-1] = strings.TrimSpace(string(last)) + "…"
	}
	if len(lines) == 0 {
		lines = []string{text}
	}
	return lines
}
