package richtext

import (
	"strings"
	"testing"
)

func TestSanitize(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{"plain text becomes paragraphs", "First para.\nSame para.\n\nSecond 3 < 4 & more", "<p>First para.<br>Same para.</p><p>Second 3 &lt; 4 &amp; more</p>"},
		{"allowed tags stay", "<h2>Title</h2><p><strong>Bold</strong> and <em>it</em></p><ul><li>a</li></ul><ol><li>b</li></ol>", "<h2>Title</h2><p><strong>Bold</strong> and <em>it</em></p><ul><li>a</li></ul><ol><li>b</li></ol>"},
		{"h1 becomes h2, h4 becomes h3", "<h1>A</h1><h4>B</h4>", "<h2>A</h2><h3>B</h3>"},
		{"b and i are mapped", "<p><b>x</b><i>y</i></p>", "<p><strong>x</strong><em>y</em></p>"},
		{"script removed", `<p>hi</p><script>alert(1)</script>`, "<p>hi</p>"},
		{"styles and spans stripped", `<p style="color:red"><span style="font-size:20px">big</span></p>`, "<p>big</p>"},
		{"javascript links dropped", `<p><a href="javascript:alert(1)">x</a></p>`, "<p>x</p>"},
		{"external link hardened", `<p><a href="https://example.com" onclick="x()">x</a></p>`, `<p><a href="https://example.com" rel="noreferrer noopener" target="_blank">x</a></p>`},
		{"mailto allowed", `<p><a href="mailto:a@b.c">mail</a></p>`, `<p><a href="mailto:a@b.c">mail</a></p>`},
		{"images and iframes removed", `<p>a<img src="x" onerror="y"><iframe src="z"></iframe></p>`, "<p>a</p>"},
		{"empty paragraphs removed", "<p></p><p>x</p><p><br></p>", "<p>x</p>"},
		{"nothing visible is empty", "<p> </p>", ""},
		{"blank is empty", "   ", ""},
		{"less-than in plain text is text", "IELTS < 6 is not enough", "<p>IELTS &lt; 6 is not enough</p>"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := Sanitize(c.in)
			if got != c.want {
				t.Fatalf("Sanitize(%q)\n got  %q\n want %q", c.in, got, c.want)
			}
		})
	}
}

func TestSanitizeIsIdempotent(t *testing.T) {
	in := `<h1>T</h1><p><a href="https://x.org">x</a> <b>b</b></p>`
	once := Sanitize(in)
	if twice := Sanitize(once); twice != once {
		t.Fatalf("not idempotent:\n%q\n%q", once, twice)
	}
}

func TestSanitizeInlineDropsHeadings(t *testing.T) {
	got := SanitizeInline("<h2>Q</h2><p>A</p>")
	if strings.Contains(got, "<h2>") {
		t.Fatalf("heading kept: %q", got)
	}
	if got != "<p>Q</p><p>A</p>" {
		t.Fatalf("got %q", got)
	}
}

func TestPlainTextAndWordCount(t *testing.T) {
	h := "<h2>Intro</h2><p>Two words</p><ul><li>three</li></ul>"
	if got := PlainText(h); got != "Intro Two words three" {
		t.Fatalf("PlainText = %q", got)
	}
	if got := WordCount(h); got != 4 {
		t.Fatalf("WordCount = %d", got)
	}
}
