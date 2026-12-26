package content

import (
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCleanBody(t *testing.T) {
	t.Parallel()

	tcs := map[string]struct {
		body string
		want string
	}{
		"plain": {body: "\nOne *two*.\n\n- three\n", want: "One *two*.\n\n- three"},
		"youtube id": {
			body: `{{< youtube id="abc-1" autoplay="true" >}}`,
			want: "[Watch the video on YouTube](https://www.youtube.com/watch?v=abc-1)",
		},
		"youtube position": {
			body: "{{< youtube abc_1 >}}",
			want: "[Watch the video on YouTube](https://www.youtube.com/watch?v=abc_1)",
		},
		"figure": {
			body: `{{< figure src="a.png" caption="A cat" />}}`,
			want: "[View image: A cat](https://example.com/posts/2024/01/x/a.png)",
		},
		"highlight": {
			body: "One.\n\n{{< highlight go \"linenos=table\" >}}\nx := a <b && c> d\n{{< /highlight >}}",
			want: "One.\n\n```go\nx := a <b && c> d\n```",
		},
		"commented shortcode": {body: "```\n{{</* youtube abc */>}}\n```", want: "```\n{{< youtube abc >}}\n```"},
		"Go template": {
			body: "```\n{{ .Values.x }} {{- if .y }}\n```",
			want: "```\n{{ .Values.x }} {{- if .y }}\n```",
		},
		"image from the root": {body: "![k8up](/k8up.svg)", want: "[View image: k8up](https://example.com/k8up.svg)"},
		"image in a bundle": {
			body: `![cat](cat.png "A cat")`,
			want: "[View image: cat](https://example.com/posts/2024/01/x/cat.png)",
		},
		"image on another": {body: "![](https://a.b/c.gif)", want: "[View image](https://a.b/c.gif)"},
		"image in a link":  {body: "[![Go](/go.svg)](https://go.dev)", want: "[View image: Go](https://go.dev)"},
		"relative link": {
			body: "[one](/posts/) [`two`](#three)",
			want: "[one](https://example.com/posts/) [`two`](https://example.com/posts/2024/01/x/#three)",
		},
		"absolute link": {
			body: "[one](https://a.b/%7Ec?d=e#f) <https://a.b>",
			want: "[one](https://a.b/%7Ec?d=e#f) <https://a.b>",
		},
		"HTML": {
			body: "A <kbd class=\"k\">key</kbd>,<br/>and<!-- a\nnote --> more.",
			want: "A key, and more.",
		},
		"HTML block": {
			body: "<details>\n<summary>More</summary>\n\nText.\n\n</details>",
			want: "More\n\nText.",
		},
		"HTML script": {body: "One.\n\n<script>\nlet a = 1\n</script>\n\nTwo.", want: "One.\n\n\n\nTwo."},
		"HTML image": {
			body: `<img width=4 src="/a.png" alt='A cat'>`,
			want: "[View image: A cat](https://example.com/a.png)",
		},
		"HTML link": {
			body: `See <a class="c" href="/doc"><b>the</b> doc</a> or <a href='https://a.b'>it</a>.<a id="x"></a>`,
			want: "See [the doc](https://example.com/doc) or [it](https://a.b).",
		},
		"HTML image in a link": {
			body: `<a href="https://a.b"><img src="/a.png" alt="A"></a>`,
			want: "[View image: A](https://a.b)",
		},
		"reference links": {
			body: "[one][r] [^1]\n\n[r]: /posts/ \"Posts\"\n[s]: <x.md>\n[^1]: A note.",
			want: "[one][r] [^1]\n\n[r]: https://example.com/posts/ \"Posts\"\n[s]: <https://example.com/posts/2024/01/x/x.md>\n[^1]: A note.",
		},
		"less than": {body: "1 < 2 and 3 > 2", want: "1 < 2 and 3 > 2"},
		"attributes": {
			body: "## Title {#id .c}\n\nText.\n{.center}\n\n> Quote.\n{width=\"4\"}",
			want: "## Title\n\nText.\n\n\n> Quote.",
		},
		"HTML in a code span": {body: "Run `dev@<arch>` or ``a ` <b>``.", want: "Run `dev@<arch>` or ``a ` <b>``."},
		"markup in code fence": {
			body: "```html\n<b>![a](/b)</b>\n{.c}\n```",
			want: "```html\n<b>![a](/b)</b>\n{.c}\n```",
		},
		"code fence in a list": {body: "- one\n\n  ~~~\n  <b>\n  ~~~", want: "- one\n\n  ~~~\n  <b>\n  ~~~"},
	}
	for name, tc := range tcs {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			u, err := url.Parse("https://example.com/posts/2024/01/x/")
			require.NoError(t, err)

			got, err := cleanBody(tc.body, u)
			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestUnknownShortcodes(t *testing.T) {
	t.Parallel()

	for _, body := range []string{
		"{{% note %}}\nRead *this*.\n{{% /note %}}", `[rel]({{< relref "a.md" >}})`, "{{< spotify album x >}}",
	} {
		_, err := cleanBody(body, &url.URL{})
		require.ErrorIs(t, err, errShortcode, body)
	}
}

func TestCountWords(t *testing.T) {
	t.Parallel()

	tcs := map[string]struct {
		body string
		want int
	}{
		"empty":   {"", 0},
		"marks":   {"## One *two*\n\n- three\n- four\n\n> five\nsix\n\n---\n\n1. seven", 7},
		"table":   {"| a | b |\n|---|---|\n| c d | |", 4},
		"links":   {"[one two](https://a.b/c) <https://a.b>", 3},
		"code":    {"`a b` c\n\n```go\nx := 1\n```\n\n    y z", 8},
		"in word": {"un*believ*able", 1},
	}
	for name, tc := range tcs {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tc.want, countWords([]byte(tc.body)))
		})
	}
}
