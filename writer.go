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

// Copyright 2023 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package fastjson

import (
	"slices"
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

// Note: code below adapted from Go's encoding/json/internal/jsonwire
// (AppendQuote in encoding/json/v2), preserving fastjson's existing escaping
// behavior (HTML characters, U+2028/U+2029, and \ufffd for invalid UTF-8).

// StringContents is the same as String, but without the surrounding quotes.
func (w *Writer) StringContents(s string) {
	// Fast path: scan pure-ASCII strings that need no escaping.
	for n := 0; uint(len(s)) > uint(n); n++ {
		if c := s[n]; c >= utf8.RuneSelf || escapeASCII[c] != 0 {
			w.stringContentsSlow(s, n)
			return
		}
	}
	w.RawString(s)
}

func (w *Writer) stringContentsSlow(s string, n int) {
	var i int
	dst := slices.Grow(w.buf, len(s))
	for {
		if c := s[n]; c < utf8.RuneSelf {
			// Handle escaping of single-byte ASCII.
			dst = append(dst, s[i:n]...)
			dst = appendEscapedASCII(dst, c)
			n++
			i = n
		} else {
			// Handle multi-byte Unicode.
			r, rn := utf8.DecodeRuneInString(s[n:])
			n += rn
			switch {
			case r == utf8.RuneError && rn == 1:
				dst = append(dst, s[i:n-rn]...)
				dst = append(dst, `\ufffd`...)
				i = n
			case r == '\u2028' || r == '\u2029':
				dst = append(dst, s[i:n-rn]...)
				dst = appendEscapedUTF16(dst, uint16(r))
				i = n
			}
		}
		// Scan forward through ASCII bytes that need no escaping.
		for uint(len(s)) > uint(n) {
			if c := s[n]; c >= utf8.RuneSelf || escapeASCII[c] != 0 {
				break
			}
			n++
		}
		if uint(len(s)) <= uint(n) {
			break
		}
	}
	w.buf = append(dst, s[i:]...)
}

func appendEscapedASCII(dst []byte, c byte) []byte {
	switch c {
	case '"', '\\':
		dst = append(dst, '\\', c)
	case '\b':
		dst = append(dst, "\\b"...)
	case '\f':
		dst = append(dst, "\\f"...)
	case '\n':
		dst = append(dst, "\\n"...)
	case '\r':
		dst = append(dst, "\\r"...)
	case '\t':
		dst = append(dst, "\\t"...)
	default:
		dst = appendEscapedUTF16(dst, uint16(c))
	}
	return dst
}

func appendEscapedUTF16(dst []byte, x uint16) []byte {
	const hex = "0123456789abcdef"
	return append(dst, '\\', 'u', hex[(x>>12)&0xf], hex[(x>>8)&0xf], hex[(x>>4)&0xf], hex[(x>>0)&0xf])
}
