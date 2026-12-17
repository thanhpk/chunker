// Package chunker provides utilities for splitting text into smaller, manageable chunks.
//
// All sizes are counted in bytes of UTF-8, not in characters: a Vietnamese
// letter such as "ồ" takes 3 bytes, an emoji 4.
package chunker

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// FirstChunk returns the first chunk of text: a prefix of at most maxSize
// bytes, cut after a sentence end ('.', ';', newline) or a space when one lies
// past minSize, and never inside an http(s) link when it can avoid it.
//
// A minSize of 0 or less means maxSize, and a minSize above maxSize is lowered
// to maxSize. For a non-empty text and a positive maxSize the chunk is never
// empty: when nothing fits, it is cut at maxSize, and it holds one rune even
// if that rune alone is longer than maxSize. Invalid or unprintable runes are
// removed from the result.
func FirstChunk(text string, minSize, maxSize int) string {
	if maxSize <= 0 {
		return ""
	}

	if minSize <= 0 || minSize > maxSize {
		minSize = maxSize
	}

	if len(text) <= minSize {
		return SanitizeUnicode(text)
	}

	if !utf8.ValidString(text) {
		text = replaceInvalidBytes(text)
	}
	chunk, _ := firstChunk(text, minSize, maxSize, nil)
	return SanitizeUnicode(chunk)
}

// firstChunk is the core of FirstChunk. text must be valid UTF-8 and longer
// than minSize, and 0 < minSize <= maxSize. The returned chunk is a non-empty
// prefix of text. It only looks at the bytes it needs, so its cost does not
// depend on len(text). scratch is reused for its working memory and returned
// for the next call.
func firstChunk(text string, minSize, maxSize int, scratch []bool) (string, []bool) {
	// The text is split into consecutive parts, all prefixes of text:
	// candidate = text[:cEnd], fragment = text[cEnd:fEnd], link = text[fEnd:i].
	// cEnd never goes past maxSize.
	cEnd, fEnd := 0, 0
	isLink := false

	// isLinkRune[i] reports whether byte i belongs to a link. It only grows
	// when a link is found, and only as far as the scan goes.
	isLinkRune := scratch[:0]

	lastindex := LastRuneByteIndex(text)

	for i, r := range text {
		size := 1
		if r >= utf8.RuneSelf {
			size = utf8.RuneLen(r)
		}

		// Link detection
		if !isLink && r == 'h' && isStartWithLink(text[i:]) {
			isLink = true
		}

		if isLink && (r == '\n' || r == ' ' || r == ')') {
			isLink = false
		}

		if isLink && i-fEnd > 1024 {
			isLink = false
		}

		if isLink {
			for len(isLinkRune) < i+size {
				isLinkRune = append(isLinkRune, false)
			}
			for k := i; k < i+size; k++ {
				isLinkRune[k] = true
			}

			// If adding this part of the link makes us exceed maxSize, we should stop.
			if i+size > maxSize {
				// We reached the limit while in a link.
				// Commit what we have in fragment to candidate (if it fits).
				if fEnd <= maxSize {
					cEnd = fEnd
				}
				break
			}
			if i != lastindex {
				continue
			}
			// The text ends with this link: it closes the fragment below.
		}

		// The pending link (if any) and r join the fragment.
		fEnd = i + size

		if fEnd > maxSize {
			// r does not fit. Keep what comes before it when the candidate is
			// still too small, then stop.
			if cEnd < minSize {
				cEnd = i
			}
			break
		}

		if r == '.' || r == '\n' || r == ';' || i == lastindex {
			cEnd = fEnd
		}
	}

	candidate := text[:cEnd]

	// Second pass: backward search for a good break point
	lasti := len(candidate)
	// Only perform backward search if we haven't reached the end of the text
	if len(candidate) < len(text) {
		// Separators are ASCII, so looking at single bytes is safe: no byte of
		// a multi-byte rune can be mistaken for one.
		for ri := len(candidate) - 1; ri >= 0; ri-- {
			if ri < len(isLinkRune) && isLinkRune[ri] {
				// We are in the middle of a link.
				// Find where the link starts and break BEFORE it.
				for ri > 0 && isLinkRune[ri-1] {
					ri--
				}
				lasti = ri
				break
			}

			if r := candidate[ri]; r == ' ' || r == '.' || r == '\n' || r == ';' {
				if ri >= minSize {
					lasti = ri + 1
				}
				break
			}
		}
	}

	if lasti == 0 {
		// Breaking before a link left nothing: keep the candidate whole.
		lasti = len(candidate)
	}
	if lasti == 0 {
		// Nothing fits, as with a link or a word longer than maxSize: cut it
		// at maxSize, keeping at least one rune.
		_, lasti = utf8.DecodeRuneInString(text)
		for lasti < len(text) {
			_, size := utf8.DecodeRuneInString(text[lasti:])
			if lasti+size > maxSize {
				break
			}
			lasti += size
		}
	}

	return text[:lasti], isLinkRune
}

// replaceInvalidBytes replaces every invalid byte of s with U+FFFD, the way
// ranging over s decodes it.
func replaceInvalidBytes(s string) string {
	var sb strings.Builder
	sb.Grow(len(s) + 16)
	for _, r := range s {
		sb.WriteRune(r)
	}
	return sb.String()
}

// isStartWithLink checks if the given text starts with "http://" or "https://".
func isStartWithLink(text string) bool {
	return strings.HasPrefix(text, "http://") || strings.HasPrefix(text, "https://")
}

// Chunk splits text into chunks of at most chunkSize bytes, where each chunk
// repeats up to about chunkOverlap bytes from the end of the one before.
// Chunks are cut the way FirstChunk cuts them. Every non-space character of
// the text is in at least one chunk; space between chunks may be dropped.
//
// A chunkSize below 2 is raised to 2, and a chunkOverlap below 0 is raised
// to 0. A chunk is longer than chunkSize only when a single rune is.
// Invalid or unprintable runes are removed first.
func Chunk(text string, chunkSize int, chunkOverlap int) []string {
	chunks, _ := chunkWithOffsets(text, chunkSize, chunkOverlap)
	return chunks
}

// chunkWithOffsets is Chunk, and also returns where each chunk starts in the
// text once sanitized and trimmed.
func chunkWithOffsets(text string, chunkSize int, chunkOverlap int) ([]string, []int) {
	if chunkSize < 2 {
		chunkSize = 2
	}

	if chunkOverlap < 0 {
		chunkOverlap = 0
	}
	if chunkOverlap > chunkSize-1 {
		chunkOverlap = chunkSize - 1
	}
	removeSize := chunkSize - chunkOverlap

	chunks := []string{}
	var offsets []int
	var scratch []bool
	// Invalid bytes and unwanted runes are removed once here, so every chunk
	// below is a prefix of an already clean text.
	text = SanitizeUnicode(text)
	text = strings.TrimSpace(text)

	pos := 0
	for pos < len(text) {
		rest := text[pos:]
		var chunk string
		chunk, scratch = cleanFirstChunk(rest, chunkSize/2, chunkSize, scratch)
		chunks = append(chunks, chunk)
		offsets = append(offsets, pos)

		if len(chunk) >= len(rest) {
			break
		}

		// The next chunk starts after removechunk. It must not start past
		// the end of this chunk, or the text in between would be lost.
		var removechunk string
		removechunk, scratch = cleanFirstChunk(rest, removeSize/2, removeSize, scratch)
		step := min(len(removechunk), len(chunk))

		rest = strings.TrimLeftFunc(rest[step:], unicode.IsSpace)
		pos = len(text) - len(rest)
	}
	return chunks, offsets
}

// cleanFirstChunk is FirstChunk for a non-empty text that SanitizeUnicode has
// already cleaned: any prefix of it is clean too, so no further pass is
// needed. maxSize must be positive.
func cleanFirstChunk(text string, minSize, maxSize int, scratch []bool) (string, []bool) {
	if minSize <= 0 || minSize > maxSize {
		minSize = maxSize
	}
	if len(text) <= minSize {
		return text, scratch
	}
	return firstChunk(text, minSize, maxSize, scratch)
}

// Substring returns a substring of s from start (inclusive) to end (exclusive)
// based on rune count, not byte count.
func Substring(s string, start int, end int) string {
	if s == "" {
		return ""
	}

	var startIdx, endIdx int
	var i int
	foundStart := false
	for byteIdx := range s {
		if i == start {
			startIdx = byteIdx
			foundStart = true
		}
		if i == end {
			endIdx = byteIdx
			return s[startIdx:endIdx]
		}
		i++
	}
	if foundStart {
		return s[startIdx:]
	}
	return ""
}

// LastRuneByteIndex returns the byte index of the last rune in a string.
// It returns -1 if the string is empty.
func LastRuneByteIndex(s string) int {
	if s == "" {
		return -1
	}
	_, size := utf8.DecodeLastRuneInString(s)
	if size <= 0 {
		return -1
	}
	return len(s) - size
}

// isInvalidRune reports whether a rune is invalid or unwanted for text display.
func isInvalidRune(r rune) bool {
	if r == utf8.RuneError {
		return true
	}
	if (r < 0x20 && r != '\n' && r != '\t') || (r >= 0x7f && r < 0xa0) {
		return true
	}
	if (r >= 0xFDD0 && r <= 0xFDEF) || (r&0xFFFF == 0xFFFE) || (r&0xFFFF == 0xFFFF) {
		return true
	}
	if !unicode.IsPrint(r) && !unicode.IsSpace(r) {
		return true
	}
	return false
}

// SanitizeUnicode removes all invalid or unwanted Unicode runes.
func SanitizeUnicode(s string) string {
	// Find the first rune to remove; most texts have none.
	first := -1
	for i, r := range s {
		if isInvalidRune(r) {
			first = i
			break
		}
	}
	if first < 0 {
		return s
	}

	var sb strings.Builder
	sb.Grow(len(s))
	sb.WriteString(s[:first])
	keep := -1 // start of the current run of runes to keep, -1 if none
	for i, r := range s[first:] {
		i += first
		if isInvalidRune(r) {
			if keep >= 0 {
				sb.WriteString(s[keep:i])
				keep = -1
			}
		} else if keep < 0 {
			keep = i
		}
	}
	if keep >= 0 {
		sb.WriteString(s[keep:])
	}
	return sb.String()
}
