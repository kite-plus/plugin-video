package main

import (
	"strings"
	"testing"
)

// A link on a line of its own becomes a player, which is the whole point:
// an author pastes an address and gets a video, as with a picture.
func TestAPastedVideoLinkBecomesAPlayer(t *testing.T) {
	page := `<p><a href="https://cdn.example.com/demo.mp4">https://cdn.example.com/demo.mp4</a></p>`

	got := Player(page)
	want := markup("https://cdn.example.com/demo.mp4", "video/mp4")
	if got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

// A file of the site's own is named the way the attachment panel names it: a
// bare filename beside the page, or a path from the site's root. The address
// is left exactly as written, because the browser resolves it against the page.
func TestAVideoFileOfTheSiteBecomesAPlayer(t *testing.T) {
	for _, href := range []string{
		"clip.mp4",
		"/videos/clip.mp4",
		"CLIP.MP4",
		"clip.mp4?t=10",
		"clips/演示.webm",
		"//cdn.example.com/demo.mp4",
	} {
		page := `<p><a href="` + href + `">` + href + `</a></p>`

		got := Player(page)
		if want := markup(href, videoTypeOf(href)); got != want {
			t.Errorf("%s became:\n%s\nwant:\n%s", href, got, want)
		}
	}
}

// The kind of file is stated, because a file behind a CDN is often served as
// application/octet-stream, and a browser refuses to play what it cannot name.
func TestThePlayerNamesTheKindOfFile(t *testing.T) {
	for _, c := range []struct{ href, kind string }{
		{"https://cdn.example.com/demo.mp4", "video/mp4"},
		{"https://cdn.example.com/demo.webm", "video/webm"},
		{"https://cdn.example.com/demo.ogg", "video/ogg"},
		{"clip.mp4", "video/mp4"},
		{"clip.WEBM?#t=1", "video/webm"},
	} {
		page := `<p><a href="` + c.href + `">` + c.href + `</a></p>`

		got := Player(page)
		if want := markup(c.href, c.kind); got != want {
			t.Errorf("%s was played as:\n%s\nwant:\n%s", c.href, got, want)
		}
	}
}

// The text of the link is a caption, not a filename: the address decides.
func TestTheLinkTextDoesNotHaveToMatchTheFile(t *testing.T) {
	page := `<p><a href="clip.mp4">看这里</a></p>`

	if got := Player(page); !strings.Contains(got, `src="clip.mp4"`) {
		t.Errorf("a captioned link stayed a link:\n%s", got)
	}
}

// The same address pasted as a picture is a broken image otherwise, so it is
// taken too.
func TestAPastedVideoPictureBecomesAPlayer(t *testing.T) {
	page := `<p><img src="https://cdn.example.com/demo.webm" alt=""></p>`

	if got := Player(page); !strings.Contains(got, `<video`) {
		t.Errorf("a picture of a video stayed a picture:\n%s", got)
	}
}

// A link in a sentence is prose and is left alone.
func TestALinkInASentenceIsProse(t *testing.T) {
	for _, page := range []string{
		`<p>See <a href="https://cdn.example.com/demo.mp4">the demo</a> first.</p>`,
		`<p>See <a href="clip.mp4">the clip</a> first.</p>`,
	} {
		if got := Player(page); got != page {
			t.Errorf("a sentence was rewritten:\n%s", got)
		}
	}
}

// A page about videos shows addresses that must not play.
func TestALinkInACodeBlockIsLeftAsWritten(t *testing.T) {
	page := `<pre><code>&lt;p&gt;&lt;a href="https://cdn.example.com/demo.mp4"&gt;&lt;/a&gt;&lt;/p&gt;
</code></pre><p><a href="https://cdn.example.com/demo.mp4">https://cdn.example.com/demo.mp4</a></p>`

	got := Player(page)
	if !strings.Contains(got, "&lt;p&gt;&lt;a href") {
		t.Errorf("the example inside the code block was rewritten:\n%s", got)
	}
	if strings.Count(got, "<video") != 1 {
		t.Errorf("the paragraph outside it was not the only player:\n%s", got)
	}
}

// An address that names no video, or no site, is left as written. A relative
// address is only a file of the site when it ends like one, so the links of a
// page are not turned into players by accident.
func TestAnAddressThatIsNotAVideoIsLeftAlone(t *testing.T) {
	for _, href := range []string{
		"https://example.com/about",
		"/about",
		"clip.html",
		"clip.pdf",
		"#section",
		"mailto:someone@example.com",
		"javascript:alert(1)",
		"ftp://example.com/clip.mp4",
	} {
		page := `<p><a href="` + href + `">` + href + `</a></p>`

		if got := Player(page); got != page {
			t.Errorf("%s became:\n%s", href, got)
		}
	}
}

// The platforms an author pastes an address from are played by their own
// player, without cookies until the frame is shown.
func TestAPlatformLinkBecomesTheirPlayer(t *testing.T) {
	cases := map[string]string{
		`<p><a href="https://www.bilibili.com/video/BV1xx411c7mD">x</a></p>`: "player.bilibili.com/player.html?bvid=BV1xx411c7mD",
		`<p><a href="https://www.youtube.com/watch?v=dQw4w9WgXcQ">x</a></p>`: "youtube-nocookie.com/embed/dQw4w9WgXcQ",
		`<p><a href="https://youtu.be/dQw4w9WgXcQ">x</a></p>`:                "youtube-nocookie.com/embed/dQw4w9WgXcQ",
	}
	for page, want := range cases {
		got := Player(page)
		if !strings.Contains(got, want) {
			t.Errorf("%s did not become a player at %s:\n%s", page, want, got)
		}
	}
}

// markup is what these tests expect for a file of the given kind.
func markup(src, kind string) string {
	return `<figure class="video"><video controls playsinline preload="metadata"><source src="` +
		src + `" type="` + kind + `"></video></figure>`
}

// videoTypeOf is the kind these tests expect a name to stand for, from its
// ending before any query or fragment.
func videoTypeOf(href string) string {
	name := strings.ToLower(strings.SplitN(strings.SplitN(href, "?", 2)[0], "#", 2)[0])
	switch {
	case strings.HasSuffix(name, ".webm"):
		return "video/webm"
	case strings.HasSuffix(name, ".ogg"):
		return "video/ogg"
	}
	return "video/mp4"
}
