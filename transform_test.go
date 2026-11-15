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
	want := `<figure class="video"><video controls playsinline preload="metadata" src="https://cdn.example.com/demo.mp4"></video></figure>`
	if got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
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
	page := `<p>See <a href="https://cdn.example.com/demo.mp4">the demo</a> first.</p>`

	if got := Player(page); got != page {
		t.Errorf("a sentence was rewritten:\n%s", got)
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

// An address that is not a video, or names no site, is left as written.
func TestAnAddressThatIsNotAVideoIsLeftAlone(t *testing.T) {
	for _, page := range []string{
		`<p><a href="https://example.com/about">https://example.com/about</a></p>`,
		`<p><a href="/relative/demo.mp4">/relative/demo.mp4</a></p>`,
		`<p><a href="mailto:someone@example.com">someone@example.com</a></p>`,
	} {
		if got := Player(page); got != page {
			t.Errorf("%s became:\n%s", page, got)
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
