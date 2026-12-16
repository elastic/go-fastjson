package fastjson

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

func TestWriterReset(t *testing.T) {
	var w Writer
	w.String("foo")
	capBefore := cap(w.Bytes())
	w.Reset()
	if len(w.Bytes()) != 0 {
		t.Fatalf("expected w.Bytes() to be reset")
	}
	if cap(w.Bytes()) != capBefore {
		t.Fatalf("expected w.Bytes() capacity to be retained")
	}
}

func TestWriterRewind(t *testing.T) {
	var w Writer
	w.String("foo")
	before := w.Size()
	w.RawByte(',')
	w.String("bar")
	assertEncoded(t, &w, `"foo","bar"`)

	w.Rewind(before)
	assertEncoded(t, &w, `"foo"`)
}

func TestWriterTime(t *testing.T) {
	var w Writer
	w.Time(time.Unix(0, 0).UTC(), time.RFC1123Z)
	assertEncoded(t, &w, `Thu, 01 Jan 1970 00:00:00 +0000`)
}

func TestWriterString(t *testing.T) {
	var i rune
	for i = 0; i < utf8.MaxRune; i++ {
		s := string(i)
		var w Writer
		w.String(s)

		expected, err := json.Marshal(s)
		if err != nil {
			t.Errorf("json.Marshal returned unexpected error: %v", err)
		}

		got := w.Bytes()
		if !bytes.Equal(expected, got) {
			t.Errorf("rune %d: expected '%s', got '%s'", i, expected, got)
		}
	}
}

func TestWriterStringEscapes(t *testing.T) {
	var w Writer
	w.StringContents("\t\r\n\\\"\x00")
	assertEncoded(t, &w, `\t\r\n\\\"\u0000`)

	w.Reset()
	w.StringContents("<>&")
	assertEncoded(t, &w, `\u003c\u003e\u0026`)

	w.Reset()
	w.StringContents("\u2028\u2029")
	assertEncoded(t, &w, `\u2028\u2029`)

	w.Reset()
	w.StringContents("世界")
	assertEncoded(t, &w, "世界")

	w.Reset()
	w.StringContents(string([]byte{255}))
	assertEncoded(t, &w, `\ufffd`)
}

func TestEscapeASCII(t *testing.T) {
	for c := 0; c < utf8.RuneSelf; c++ {
		want := c < 0x20 || c == '"' || c == '\\' || c == '<' || c == '>' || c == '&'
		if got := escapeASCII[c] != 0; got != want {
			t.Errorf("byte %#x: escape=%v, want %v", c, got, want)
		}
	}
}

func TestStringContents(t *testing.T) {
	// All valid UTF-8 strings (including HTML characters and U+2028/U+2029)
	// must match encoding/json identically.
	samples := []string{
		"",
		"plain",
		"line\nbreak\t\r",
		"\"\"\"\b\f\n\r\t\\",
		"<html>&\"\\>",
		"<script>alert('test')</script>",
		"\u2028sep\u2029",
		"世界",
		"hello 世界 مرحبا мир",
		"\ufffd",
		strings.Repeat("a", 20) + "\x7f" + strings.Repeat("b", 20),
		strings.Repeat("x", 1000),
		strings.Repeat("a", 500) + "\"" + strings.Repeat("b", 500),
		strings.Repeat("世界", 50),
	}
	for n := 0; n <= 33; n++ {
		samples = append(samples, strings.Repeat("a", n))
	}
	for pos := 0; pos < 64; pos++ {
		buf := []byte(strings.Repeat("a", 64))
		buf[pos] = '"'
		samples = append(samples, string(buf))
		buf = []byte(strings.Repeat("b", 64))
		buf[pos] = 0x1b
		samples = append(samples, string(buf))
		buf = []byte(strings.Repeat("c", 64))
		buf[pos] = '<'
		samples = append(samples, string(buf))
	}
	for pos := 0; pos < 32; pos++ {
		prefix := strings.Repeat("a", pos)
		suffix := strings.Repeat("b", 32-pos)
		samples = append(samples, prefix+"世"+suffix)
		samples = append(samples, prefix+"\u2028"+suffix)
	}
	for _, s := range samples {
		want, err := json.Marshal(s)
		if err != nil {
			t.Fatal(err)
		}
		var w Writer
		w.String(s)
		if !bytes.Equal(w.Bytes(), want) {
			t.Errorf("input %q\nwant %s\ngot  %s", s, want, w.Bytes())
		}
	}

	// Invalid UTF-8 bytes remain escaped as \ufffd (preserving existing
	// behavior across Go versions).
	invalidUTF8Cases := []struct {
		in   string
		want string
	}{
		{in: string([]byte{0xff}), want: `"\ufffd"`},
		{in: "世界\"<>\xffa", want: `"世界\"\u003c\u003e\ufffda"`},
		{in: string([]byte{0xff, 'a', 0xc3, 0x28}), want: `"\ufffda\ufffd("`},
		{in: string([]byte{0xed, 0xa0, 0x80}), want: `"\ufffd\ufffd\ufffd"`},
		{in: "a\x80\ufffdb", want: `"a\ufffd` + "\ufffd" + `b"`},
	}
	for pos := 0; pos < 32; pos++ {
		prefix := strings.Repeat("a", pos)
		suffix := strings.Repeat("b", 32-pos)
		invalidUTF8Cases = append(invalidUTF8Cases, struct{ in, want string }{
			in:   prefix + string([]byte{0xff}) + suffix,
			want: `"` + prefix + `\ufffd` + suffix + `"`,
		})
	}
	for _, tc := range invalidUTF8Cases {
		var w Writer
		w.String(tc.in)
		if got := string(w.Bytes()); got != tc.want {
			t.Errorf("input %q\nwant %q\ngot  %q", tc.in, tc.want, got)
		}
	}
}

var stringBenchCases = []struct {
	name string
	s    string
}{
	{name: "Empty", s: ""},
	{name: "Short3", s: "GET"},
	{name: "Short", s: "hello"},
	{name: "Short12", s: "transactions"},
	{name: "UUID32", s: "4bf92f3577b34da6a3ce929d0e0e4736"},
	{name: "NoEscape", s: "hello world this is a simple string"},
	{name: "FewEscapes", s: "hello \"world\" this is a string"},
	{name: "ManyEscapes", s: "\t\r\n\\\"\x00\t\r\n\\\"\x00"},
	{name: "LongNoEscape", s: "the quick brown fox jumps over the lazy dog multiple times in this benchmark"},
	{name: "UTF8", s: "hello 世界 مرحبا мир"},
	{name: "HTMLEscape", s: "<script>alert('test')</script>"},
	{name: "ASCII1K", s: strings.Repeat("a", 1024)},
	{name: "ASCII4K", s: strings.Repeat("a", 4096)},
	{name: "QuoteMid1K", s: strings.Repeat("a", 500) + "\"" + strings.Repeat("b", 500)},
	{name: "UTF81K", s: strings.Repeat("世界", 200)},
}

func BenchmarkString(b *testing.B) {
	w := Writer{
		buf: make([]byte, 0, 1024),
	}
	b.Run("string", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			w.Reset()
			w.String("foobarstring-go-fastjson")
		}
	})
	for _, tc := range stringBenchCases {
		b.Run(tc.name, func(b *testing.B) {
			w := Writer{buf: make([]byte, 0, len(tc.s)*6+64)}
			b.SetBytes(int64(len(tc.s)))
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				w.Reset()
				w.String(tc.s)
			}
		})
	}
}

func BenchmarkFloat(b *testing.B) {
	w := Writer{
		buf: make([]byte, 0, 1024),
	}
	b.Run("string", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			w.Reset()
			Marshal(&w, 3.14+float64(i))
		}
	})
}

func BenchmarkStringContents(b *testing.B) {
	for _, tc := range stringBenchCases {
		b.Run(tc.name, func(b *testing.B) {
			w := Writer{buf: make([]byte, 0, len(tc.s)*6+64)}
			b.SetBytes(int64(len(tc.s)))
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				w.Reset()
				w.StringContents(tc.s)
			}
		})
	}
}
