// Package richtext cleans the HTML written in the admin rich text editor.
//
// The editor offers a deliberately small toolbar (paragraph, H2, H3, bold,
// italic, bulleted and numbered lists, links). Everything that reaches the
// database goes through Sanitize (long text) or SanitizeInline (FAQ answers),
// which keep only those tags. Sanitizing happens on the server, on every
// save and again before the API returns the HTML, so a bad client or an old
// row can never put a script on a page.
//
// Plain text (the rows written before the editor existed) is upgraded on the
// way through: each blank-line-separated paragraph becomes a <p>.
package richtext

import (
	"html"
	"regexp"
	"strings"

	"github.com/microcosm-cc/bluemonday"
	nethtml "golang.org/x/net/html"
)

var (
	fullPolicy   = newPolicy(true)
	inlinePolicy = newPolicy(false)

	looksLikeHTML  = regexp.MustCompile(`<\s*/?\s*[a-zA-Z][a-zA-Z0-9]*[^<>]*>`)
	blankLines     = regexp.MustCompile(`\r?\n[ \t]*\r?\n`)
	emptyParagraph = regexp.MustCompile(`<p>(?:\s|&nbsp;|<br\s*/?>)*</p>`)
	spaces         = regexp.MustCompile(`\s+`)
)

func newPolicy(headings bool) *bluemonday.Policy {
	p := bluemonday.NewPolicy()
	p.AllowElements("p", "br", "strong", "em", "ul", "ol", "li")
	if headings {
		p.AllowElements("h2", "h3")
	}
	p.AllowAttrs("href").OnElements("a")
	p.AllowURLSchemes("http", "https", "mailto")
	p.RequireParseableURLs(true)
	// External links open in a new tab with rel="noopener noreferrer".
	p.AddTargetBlankToFullyQualifiedLinks(true)
	p.RequireNoReferrerOnFullyQualifiedLinks(true)
	return p
}

// Sanitize returns the long-text HTML (overviews, descriptions) reduced to
// the editor's allow-list. Plain text is converted to paragraphs first.
// Returns "" for input that holds no visible content.
func Sanitize(in string) string {
	return clean(in, fullPolicy, true)
}

// SanitizeInline is the FAQ answer variant: no headings. A heading pasted
// into an answer keeps its text as a paragraph.
func SanitizeInline(in string) string {
	return clean(in, inlinePolicy, false)
}

func clean(in string, policy *bluemonday.Policy, headings bool) string {
	in = strings.TrimSpace(in)
	if in == "" {
		return ""
	}
	var src string
	if IsHTML(in) {
		src = normalizeTags(in, headings)
	} else {
		src = FromPlainText(in)
	}
	// Sanitizing is the last step that can add markup: nothing after this
	// line may insert tags or attributes (OWASP: changing content after
	// sanitizing can undo the protection). Removing empty paragraphs only
	// deletes markup.
	out := policy.Sanitize(src)
	out = emptyParagraph.ReplaceAllString(out, "")
	out = strings.TrimSpace(out)
	if PlainText(out) == "" {
		return ""
	}
	return out
}

// IsHTML reports whether s contains at least one tag. Plain text with a
// stray "<" (for example "IELTS < 6") is not treated as HTML.
func IsHTML(s string) bool {
	return looksLikeHTML.MatchString(s)
}

// FromPlainText wraps each blank-line-separated paragraph in <p> and turns
// single line breaks into <br>. The text is escaped.
func FromPlainText(s string) string {
	parts := blankLines.Split(strings.TrimSpace(s), -1)
	var b strings.Builder
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		lines := strings.Split(strings.ReplaceAll(part, "\r\n", "\n"), "\n")
		for i := range lines {
			lines[i] = html.EscapeString(strings.TrimSpace(lines[i]))
		}
		b.WriteString("<p>")
		b.WriteString(strings.Join(lines, "<br>"))
		b.WriteString("</p>")
	}
	return b.String()
}

// tagRename maps tags that editors and Word/Google Docs pastes produce onto
// the allow-list. H1 becomes H2 because the page title is the page's only H1.
func tagRename(name string, headings bool) string {
	switch name {
	case "b":
		return "strong"
	case "i":
		return "em"
	case "h1", "h2":
		if headings {
			return "h2"
		}
		return "p"
	case "h3", "h4", "h5", "h6":
		if headings {
			return "h3"
		}
		return "p"
	case "div":
		return "p"
	}
	return name
}

// normalizeTags renames tags (see tagRename) and drops every attribute
// except href. The sanitizer runs afterwards and has the final say.
func normalizeTags(in string, headings bool) string {
	z := nethtml.NewTokenizer(strings.NewReader(in))
	var b strings.Builder
	for {
		tt := z.Next()
		switch tt {
		case nethtml.ErrorToken:
			return b.String()
		case nethtml.StartTagToken, nethtml.SelfClosingTagToken, nethtml.EndTagToken:
			tok := z.Token()
			tok.Data = tagRename(tok.Data, headings)
			attrs := tok.Attr[:0]
			for _, a := range tok.Attr {
				if a.Key == "href" {
					attrs = append(attrs, a)
				}
			}
			tok.Attr = attrs
			b.WriteString(tok.String())
		default:
			b.WriteString(z.Token().String())
		}
	}
}

// blockTags end a run of text, so PlainText puts a space after them.
var blockTags = map[string]bool{
	"p": true, "br": true, "h1": true, "h2": true, "h3": true, "h4": true,
	"li": true, "ul": true, "ol": true, "div": true, "tr": true, "td": true, "th": true,
}

// PlainText returns the visible text of an HTML fragment, whitespace
// collapsed. Used for search, excerpts and word counts.
func PlainText(in string) string {
	if !IsHTML(in) {
		return strings.TrimSpace(spaces.ReplaceAllString(in, " "))
	}
	z := nethtml.NewTokenizer(strings.NewReader(in))
	var b strings.Builder
	skip := 0
	for {
		tt := z.Next()
		switch tt {
		case nethtml.ErrorToken:
			return strings.TrimSpace(spaces.ReplaceAllString(b.String(), " "))
		case nethtml.TextToken:
			if skip == 0 {
				b.Write(z.Text())
			}
		case nethtml.StartTagToken, nethtml.EndTagToken, nethtml.SelfClosingTagToken:
			name, _ := z.TagName()
			n := string(name)
			if n == "script" || n == "style" {
				if tt == nethtml.StartTagToken {
					skip++
				} else if tt == nethtml.EndTagToken && skip > 0 {
					skip--
				}
			}
			if blockTags[n] {
				b.WriteByte(' ')
			}
		}
	}
}

// WordCount counts the words in the visible text.
func WordCount(in string) int {
	return len(strings.Fields(PlainText(in)))
}

// SanitizePtr applies Sanitize to an optional value. nil stays nil; content
// that sanitizes to nothing becomes a pointer to "" so a PATCH can clear it.
func SanitizePtr(in *string) *string {
	if in == nil {
		return nil
	}
	out := Sanitize(*in)
	return &out
}
