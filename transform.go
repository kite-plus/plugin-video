package main

import (
	stdhtml "html"
	"net/url"
	"regexp"
	"strings"
)

// A paragraph that holds nothing but a link, or nothing but a picture. The
// plugin takes only these: a link inside a sentence is prose, not a video.
var (
	aloneLink = regexp.MustCompile(`(?is)<p>\s*<a\s+href="([^"]+)"[^>]*>[^<]*</a>\s*</p>`)
	alonePic  = regexp.MustCompile(`(?is)<p>\s*<img\s+[^>]*?src="([^"]+)"[^>]*?>\s*</p>`)
	codeBlock = regexp.MustCompile(`(?is)<pre\b.*?</pre>`)
	bvid      = regexp.MustCompile(`BV[0-9A-Za-z]{10}`)
)

// Player returns the page with every video link that stands alone replaced by
// a player. What is inside a code block is left exactly as written, because a
// page about videos shows links that are not meant to play.
func Player(page string) string {
	var out strings.Builder
	last := 0
	for _, m := range codeBlock.FindAllStringIndex(page, -1) {
		out.WriteString(player(page[last:m[0]]))
		out.WriteString(page[m[0]:m[1]])
		last = m[1]
	}
	out.WriteString(player(page[last:]))
	return out.String()
}

// player replaces the links in a stretch of page that holds no code block.
func player(s string) string {
	s = aloneLink.ReplaceAllStringFunc(s, func(m string) string {
		if out := render(aloneLink.FindStringSubmatch(m)[1]); out != "" {
			return out
		}
		return m
	})
	return alonePic.ReplaceAllStringFunc(s, func(m string) string {
		if out := render(alonePic.FindStringSubmatch(m)[1]); out != "" {
			return out
		}
		return m
	})
}

// render is the markup a link stands for, or "" to leave the link as it is.
func render(raw string) string {
	text := stdhtml.UnescapeString(raw)
	if text == "" || strings.HasPrefix(text, "#") {
		return ""
	}
	u, err := url.Parse(text)
	if err != nil || (u.Scheme != "" && u.Scheme != "https" && u.Scheme != "http") {
		return ""
	}

	// An address with no host is a file of the site's own: a bundle publishes
	// its media beside its page, so "clip.mp4" reaches the file from there,
	// and "/videos/clip.mp4" names it from the site's root. The address is
	// left as written and the browser resolves it against the page.
	if u.Host == "" {
		if u.Scheme != "" {
			return ""
		}
		if videoFile(u.Path) {
			return video(text)
		}
		return ""
	}

	host := strings.TrimPrefix(strings.ToLower(u.Host), "www.")
	switch host {
	case "bilibili.com", "m.bilibili.com", "b23.tv":
		if id := bvid.FindString(u.Path + "?" + u.RawQuery); id != "" {
			return iframe("https://player.bilibili.com/player.html?bvid=" + id + "&high_quality=1&danmaku=0")
		}
	case "youtube.com", "m.youtube.com", "youtube-nocookie.com", "youtu.be":
		if id := youtubeID(u, host); id != "" {
			return iframe("https://www.youtube-nocookie.com/embed/" + id)
		}
	}

	if videoFile(u.Path) {
		return video(text)
	}
	return ""
}

// video is the player for a file the browser plays by itself.
func video(src string) string {
	return `<figure class="video"><video controls playsinline preload="metadata" src="` +
		stdhtml.EscapeString(src) + `"></video></figure>`
}

// youtubeID is the identifier of the video a YouTube address names.
func youtubeID(u *url.URL, host string) string {
	if host == "youtu.be" {
		return strings.Trim(u.Path, "/")
	}
	return u.Query().Get("v")
}

// videoFile says the address names a file a browser plays by itself.
func videoFile(path string) bool {
	lower := strings.ToLower(path)
	for _, ext := range []string{".mp4", ".webm", ".ogg"} {
		if strings.HasSuffix(lower, ext) {
			return true
		}
	}
	return false
}

// iframe is a third-party player. It waits until it is scrolled to, so a page
// with a video at the bottom asks nobody for anything until it is read.
func iframe(src string) string {
	return `<figure class="video"><iframe loading="lazy" allowfullscreen ` +
		`referrerpolicy="strict-origin-when-cross-origin" src="` +
		stdhtml.EscapeString(src) + `"></iframe></figure>`
}
