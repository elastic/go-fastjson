// Copyright 2018 Elasticsearch BV
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package fastjson

import (
	"strconv"
	"time"
	"unicode/utf8"
)

// Writer is a JSON writer, appending to an internal buffer.
//
// Writer is not safe for concurrent use. A Writer can be
// reset and reused, which will reuse the underlying buffer.
type Writer struct {
	buf []byte
}

// Bytes returns the internal buffer. The result is invalidated when Reset is called.
func (w *Writer) Bytes() []byte {
	return w.buf
}

// Size returns the current size of the buffer. Size is typically used in conjunction
// with Rewind, to mark a position to which the writer may later be rewound.
func (w *Writer) Size() int {
	return len(w.buf)
}

// Rewind rewinds the buffer such that it has size bytes, dropping everything proceeding.
func (w *Writer) Rewind(size int) {
	w.buf = w.buf[:size]
}

// Reset resets the internal []byte buffer to empty.
func (w *Writer) Reset() {
	w.buf = w.buf[:0]
}

// RawByte appends c to the buffer.
func (w *Writer) RawByte(c byte) {
	w.buf = append(w.buf, c)
}

// RawBytes appends data, unmodified, to the buffer.
func (w *Writer) RawBytes(data []byte) {
	w.buf = append(w.buf, data...)
}

// RawString appends s to the buffer.
func (w *Writer) RawString(s string) {
	w.buf = append(w.buf, s...)
}

// Uint64 appends n to the buffer.
func (w *Writer) Uint64(n uint64) {
	w.buf = strconv.AppendUint(w.buf, uint64(n), 10)
}

// Int64 appends n to the buffer.
func (w *Writer) Int64(n int64) {
	w.buf = strconv.AppendInt(w.buf, int64(n), 10)
}

// Float32 appends n to the buffer.
func (w *Writer) Float32(n float32) {
	w.buf = strconv.AppendFloat(w.buf, float64(n), 'g', -1, 32)
}

// Float64 appends n to the buffer.
func (w *Writer) Float64(n float64) {
	w.buf = strconv.AppendFloat(w.buf, float64(n), 'g', -1, 64)
}

// Bool appends v to the buffer.
func (w *Writer) Bool(v bool) {
	w.buf = strconv.AppendBool(w.buf, v)
}

// Time appends t to the buffer, formatted according to layout.
//
// The encoded time is not surrounded by quotes; it is the
// responsibility of the caller to ensure the formatted time is
// quoted as necessary.
func (w *Writer) Time(t time.Time, layout string) {
	w.buf = t.AppendFormat(w.buf, layout)
}

// String appends s, quoted and escaped, to the buffer.
func (w *Writer) String(s string) {
	w.RawByte('"')
	w.StringContents(s)
	w.RawByte('"')
}

// Note: code below taken from mailru/easyjson, adapted to use Writer.

const chars = "0123456789abcdef"

// StringContents is the same as String, but without the surrounding quotes.
//
// The three byte-run paths (safe ASCII, escapable ASCII, and non-ASCII UTF-8)
// are kept inline in this function rather than split into helpers: each path
// exceeds Go's inlining budget (80), and the resulting call overhead regressed
// short strings containing escapes or UTF-8.
func (w *Writer) StringContents(s string) {
	// p is the start of the slice not yet copied. Escapes flush s[p:i] first.
	p := 0
	for i := 0; i < len(s); {
		b := s[i]

		// Safe ASCII run: advance past bytes that can be copied verbatim.
		// htmlSafeSet entries are 0 or 1 (with non-ASCII also 0), so a chunk is
		// safe when the AND of its entries is non-zero. Reslicing s[i : i+N]
		// eliminates per-byte bounds checks, and splitting the AND into 4-byte
		// groups breaks the dependency chain. A loop over the chunk is slower.
		if htmlSafeSet[b] != 0 {
			for len(s)-i >= 16 {
				c := s[i : i+16]
				n0 := htmlSafeSet[c[0]] & htmlSafeSet[c[1]] & htmlSafeSet[c[2]] & htmlSafeSet[c[3]]
				n1 := htmlSafeSet[c[4]] & htmlSafeSet[c[5]] & htmlSafeSet[c[6]] & htmlSafeSet[c[7]]
				n2 := htmlSafeSet[c[8]] & htmlSafeSet[c[9]] & htmlSafeSet[c[10]] & htmlSafeSet[c[11]]
				n3 := htmlSafeSet[c[12]] & htmlSafeSet[c[13]] & htmlSafeSet[c[14]] & htmlSafeSet[c[15]]
				if n0&n1&n2&n3 == 0 {
					break
				}
				i += 16
			}
			if len(s)-i >= 8 {
				c := s[i : i+8]
				n0 := htmlSafeSet[c[0]] & htmlSafeSet[c[1]] & htmlSafeSet[c[2]] & htmlSafeSet[c[3]]
				n1 := htmlSafeSet[c[4]] & htmlSafeSet[c[5]] & htmlSafeSet[c[6]] & htmlSafeSet[c[7]]
				if n0&n1 != 0 {
					i += 8
				}
			}
			for i < len(s) && htmlSafeSet[s[i]] != 0 {
				i++
			}
			continue
		}

		// Escapable ASCII run: flush the preceding unescaped slice once, then
		// encode consecutive ASCII bytes that require JSON/HTML escaping.
		if b < utf8.RuneSelf {
			w.RawString(s[p:i])
			for i < len(s) && s[i] < utf8.RuneSelf && htmlSafeSet[s[i]] == 0 {
				c := s[i]
				switch c {
				case '\\':
					w.RawString(`\\`)
				case '"':
					w.RawString(`\"`)
				case '\b':
					w.RawString(`\b`)
				case '\f':
					w.RawString(`\f`)
				case '\n':
					w.RawString(`\n`)
				case '\r':
					w.RawString(`\r`)
				case '\t':
					w.RawString(`\t`)
				default:
					w.RawString(`\u00`)
					w.RawByte(chars[c>>4])
					w.RawByte(chars[c&0xf])
				}
				i++
			}
			p = i
			continue
		}

		// Non-ASCII / UTF-8 run: replace invalid UTF-8 with \ufffd and escape
		// U+2028/U+2029 (JSONP line/paragraph separators); valid runes stay in
		// the pending s[p:i] slice.
		for i < len(s) && s[i] >= utf8.RuneSelf {
			r, size := utf8.DecodeRuneInString(s[i:])
			if r == utf8.RuneError && size == 1 {
				w.RawString(s[p:i])
				w.RawString(`\ufffd`)
				i++
				p = i
				continue
			}
			if r == '\u2028' || r == '\u2029' {
				w.RawString(s[p:i])
				w.RawString(`\u202`)
				w.RawByte(chars[r&0xf])
				i += size
				p = i
				continue
			}
			i += size
		}
	}
	w.RawString(s[p:])
}
