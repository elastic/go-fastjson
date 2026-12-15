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

// Package fastjson provides a library for fast JSON encoding,
// optimised for static code generation.
//
// Fastjson functions and interfaces are structured such that
// all encoding appends to a buffer, enabling buffer reuse
// without forcing specific mechanisms such as sync.Pool. This
// enables zero-allocation encoding without incurring any
// concurrency overhead in certain applications.

// Copyright 2016 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package fastjson

// htmlSafeSet[c] is 1 when byte c can be copied unchanged into a JSON string
// embedded inside HTML <script> tags without any additional escaping.
//
// All values are 1 for printable ASCII (0x20-0x7f) except double quote ("),
// backslash (\), HTML opening and closing tags (< and >), and ampersand (&).
// ASCII control characters (0x00-0x1f) and all non-ASCII bytes (0x80-0xff,
// which must still be checked for invalid UTF-8 and U+2028/U+2029) are 0.
//
// Sizing the table to 256 eliminates bounds checks when indexing by byte, and
// using 0/1 uint8 values lets StringContents bitwise-AND several entries at
// once.
var htmlSafeSet = [256]uint8{
	' ':      1,
	'!':      1,
	'"':      0,
	'#':      1,
	'$':      1,
	'%':      1,
	'&':      0,
	'\'':     1,
	'(':      1,
	')':      1,
	'*':      1,
	'+':      1,
	',':      1,
	'-':      1,
	'.':      1,
	'/':      1,
	'0':      1,
	'1':      1,
	'2':      1,
	'3':      1,
	'4':      1,
	'5':      1,
	'6':      1,
	'7':      1,
	'8':      1,
	'9':      1,
	':':      1,
	';':      1,
	'<':      0,
	'=':      1,
	'>':      0,
	'?':      1,
	'@':      1,
	'A':      1,
	'B':      1,
	'C':      1,
	'D':      1,
	'E':      1,
	'F':      1,
	'G':      1,
	'H':      1,
	'I':      1,
	'J':      1,
	'K':      1,
	'L':      1,
	'M':      1,
	'N':      1,
	'O':      1,
	'P':      1,
	'Q':      1,
	'R':      1,
	'S':      1,
	'T':      1,
	'U':      1,
	'V':      1,
	'W':      1,
	'X':      1,
	'Y':      1,
	'Z':      1,
	'[':      1,
	'\\':     0,
	']':      1,
	'^':      1,
	'_':      1,
	'`':      1,
	'a':      1,
	'b':      1,
	'c':      1,
	'd':      1,
	'e':      1,
	'f':      1,
	'g':      1,
	'h':      1,
	'i':      1,
	'j':      1,
	'k':      1,
	'l':      1,
	'm':      1,
	'n':      1,
	'o':      1,
	'p':      1,
	'q':      1,
	'r':      1,
	's':      1,
	't':      1,
	'u':      1,
	'v':      1,
	'w':      1,
	'x':      1,
	'y':      1,
	'z':      1,
	'{':      1,
	'|':      1,
	'}':      1,
	'~':      1,
	'\u007f': 1,
}
