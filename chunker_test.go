package chunker

import (
	"math/rand"
	"os"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestSample(t *testing.T) {
	data, err := os.ReadFile("./sample.md")
	if err != nil {
		t.Fatal(err)
	}

	text := string(data)
	checkChunks(t, text, 800, 100)

	chunks, offsets := chunkWithOffsets(text, 800, 100)
	if len(chunks) != 6 {
		t.Fatalf("expected 6 chunks, got %d", len(chunks))
	}
	for i, chunk := range chunks {
		t.Logf("chunk %d (%d bytes):\n%s", i, len(chunk), chunk)
		if i == len(chunks)-1 {
			break
		}
		// Prose with sentences in range: every chunk but the last ends one.
		if !strings.HasSuffix(chunk, ".") {
			t.Errorf("chunk %d does not end a sentence: %q", i, chunk[max(0, len(chunk)-30):])
		}
		// The next chunk starts inside this one, so they overlap.
		if offsets[i+1] >= offsets[i]+len(chunk) {
			t.Errorf("chunks %d and %d do not overlap", i, i+1)
		}
	}
}

func TestSample02(t *testing.T) {
	data, err := os.ReadFile("./sample02.md")
	if err != nil {
		t.Fatal(err)
	}

	chunks := Chunk(string(data), 1048576, 1000)
	if len(chunks) != 1 {
		t.Errorf("expect %d, got %d", 1, len(chunks))
	}
}

func TestShort(t *testing.T) {
	text := "word001 word002 word003"
	chunks := Chunk(text, 5, 1)
	expect := []string{
		"word0",
		"001 ",
		"word0",
		"002 ",
		"word0",
		"003",
	}

	if len(chunks) != len(expect) {
		t.Fatalf("expected %d chunks, got %d", len(expect), len(chunks))
	}

	for i, chunk := range chunks {
		if chunk != expect[i] {
			t.Errorf("expected chunk %d to be '%s', got '%s'", i, expect[i], chunk)
		}
	}
}

func TestSimple2(t *testing.T) {
	text := "word9 word10 word11 word12"
	chunks := Chunk(text, 14, 4)
	expect := []string{
		"word9 word10 ",
		"word10 word11 ",
		"word11 word12",
	}

	if len(chunks) != len(expect) {
		t.Fatalf("expected %d chunks, got %d", len(expect), len(chunks))
	}

	for i, chunk := range chunks {
		if chunk != expect[i] {
			t.Errorf("expected chunk %d to be '%s', got '%s'", i, expect[i], chunk)
		}
	}
}

func TestSimple(t *testing.T) {
	text := "word1 word2 word3 word4 word5 word6 word7 word8 word9 word10 word11 word12"
	chunks := Chunk(text, 20, 6)

	expect := []string{
		"word1 word2 word3 ",
		"word3 word4 word5 ",
		"word5 word6 word7 ",
		"word7 word8 word9 ",
		"word9 word10 word11 ",
		"word11 word12",
	}

	if len(chunks) != len(expect) {
		t.Fatalf("expected %d chunks, got %d", len(expect), len(chunks))
	}

	for i, chunk := range chunks {
		if chunk != expect[i] {
			t.Errorf("expected chunk %d to be '%s', got '%s'", i, expect[i], chunk)
		}
	}
}

func TestLongWords(t *testing.T) {
	text := "👋 Lopadotemachoselachogaleokranioleipsanodrimhypotrimmatosilphioparaomelitokatakechymenokichlepikossyphophattoperisteralektryonoptekephalliokigklopeleiolagoiosiraiobaphetraganopterygon 👋"
	expect := []string{
		"👋 Lopadotemachoselachogaleokranioleipsanodrimhy",
		"sanodrimhypotrimmatosilphioparaomelitokatakechymen",
		"takechymenokichlepikossyphophattoperisteralektryon",
		"ralektryonoptekephalliokigklopeleiolagoiosiraiobap",
		"osiraiobaphetraganopterygon 👋",
	}

	chunks := Chunk(text, 50, 10)
	if len(chunks) != len(expect) {
		t.Fatalf("expected %d chunks, got %d", len(expect), len(chunks))
	}

	for i, chunk := range chunks {
		if chunk != expect[i] {
			t.Errorf("expected chunk %d to be '%s', got '%s'", i, expect[i], chunk)
		}
	}
}

func TestChunkMarkdown(t *testing.T) {
	text := `# Sample Product Overview

Welcome to the **Amazing Gadget**! This device helps you stay productive while looking stylish.
Check out the official website for more details: [Amazing Gadget](https://example.com/amazing-gadget).

![Amazing Gadget Photo](https://via.placeholder.com/600x300 "Amazing Gadget in Action")

## Key Features
- **Lightweight & Portable** – only 500 g.
- **Battery Life** – up to 12 hours on a single charge.
- **Connectivity** – Wi-Fi 6 and Bluetooth 5.2 support.
- **Warranty** – 2-year international coverage.

> *Tip:* Combine it with our [accessories pack](https://example.com/accessories) for the best experience.`

	expect := []string{
		`# Sample Product Overview

Welcome to the **Amazing Gadget**! This device helps you stay productive `,
		`you stay productive while looking stylish.
Check out the official website for more details: `,
		`Check out the official website for more details: [Amazing Gadget](`,
		`Gadget](https://example.com/amazing-gadget).

![Amazing Gadget `,
		`Photo](https://via.placeholder.com/600x300 "Amazing Gadget in Action")

## Key Features
`,
		`## Key Features
- **Lightweight & Portable** – only 500 g.
`,
		`- **Battery Life** – up to 12 hours on a single charge.
`,
		`- **Connectivity** – Wi-Fi 6 and Bluetooth 5.2 support.
`,
		`- **Warranty** – 2-year international coverage.

> *Tip:* Combine it with our [accessories `,
		`> *Tip:* Combine it with our [accessories pack](https://example.com/accessories) for the best `,
		`https://example.com/accessories) for the best experience.`,
	}
	chunks := Chunk(text, 100, 20)

	if len(chunks) != len(expect) {
		t.Fatalf("expected %d chunks, got %d", len(expect), len(chunks))
	}
	for i, chunk := range chunks {
		if chunk != expect[i] {
			t.Errorf("expected chunk %d to be '%s', got '%s'", i, expect[i], chunk)
		}
	}
}

func TestNoBreakInLink(t *testing.T) {
	// A link that spans across the maxSize boundary (20-30)
	text := "Click here: https://example.com/very/long/path/to/resource for more info."

	chunk := FirstChunk(text, 20, 30)

	expected := "Click here: " // It should break before the link starts
	if chunk != expected {
		t.Errorf("expected '%s', got '%s'", expected, chunk)
	}
}

func TestFirstChunk(t *testing.T) {
	testCases := []struct {
		name     string
		text     string
		min      int
		max      int
		expected string
	}{
		{
			name:     "simple sentence",
			text:     "This is a simple sentence. This is another sentence.",
			min:      20,
			max:      40,
			expected: "This is a simple sentence.",
		},
		{
			name:     "text shorter than max",
			text:     "This is a short sentence.",
			min:      20,
			max:      40,
			expected: "This is a short sentence.",
		},
		{
			name: "no sentence break in range",
			text: "This is a very long sentence that does not have any sentence breaks within the specified min and max range.",
			min:  20,
			max:  40,

			expected: "This is a very long sentence that does ",
		},
		{
			name:     "first sentence longer than max",
			text:     "This is a very long first sentence that is longer than the max length. This is a second sentence.",
			min:      20,
			max:      40,
			expected: "This is a very long first sentence that ",
		},
		{
			name:     "multiple paragraphs",
			text:     "This is the first paragraph.\n\nThis is the second paragraph.",
			min:      20,
			max:      50,
			expected: "This is the first paragraph.\n\n",
		},
		{
			name:     "multiple paragraphs with links",
			text:     "This is (https://google.com/a/b/c).\n\nThis is the second paragraph.",
			min:      20,
			max:      50,
			expected: "This is (https://google.com/a/b/c).\n\n",
		},
		{
			name:     "multiple paragraphs with links 2",
			text:     "This is (https://google.com/a/b/c).\n\nThis is the second paragraph.",
			min:      5,
			max:      10,
			expected: "This is ",
		},
		{
			name:     "first character is space",
			text:     " This is this a paragraph",
			min:      5,
			max:      10,
			expected: " This is ",
		},
		{
			name:     "first character is dot",
			text:     ".This is this a paragraph",
			min:      5,
			max:      10,
			expected: ".This is ",
		},
		{
			name:     "invalid unicode",
			text:     "Điều này có thể là nguyên nhân khiến mainboard của máy \u0017bị hư hỏng nặng và khả năng cao phải thay thế để có thể tiếp tục sử dụng.Việc sạc pin với nguồn điện không ổn định hay không đủ năng suất có thẻ khiến cho mainboard của thiết bị nói tr\u0017",
			min:      5,
			max:      1000,
			expected: "Điều này có thể là nguyên nhân khiến mainboard của máy bị hư hỏng nặng và khả năng cao phải thay thế để có thể tiếp tục sử dụng.Việc sạc pin với nguồn điện không ổn định hay không đủ năng suất có thẻ khiến cho mainboard của thiết bị nói tr",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			chunk := FirstChunk(tc.text, tc.min, tc.max)
			if chunk != tc.expected {
				t.Errorf("expected '%s', got '%s'", tc.expected, chunk)
			}
		})
	}
}

func benchText(b *testing.B, n int) string {
	data, err := os.ReadFile("./sample02.md")
	if err != nil {
		b.Fatal(err)
	}
	var sb strings.Builder
	for sb.Len() < n {
		sb.Write(data)
		sb.WriteString("\nhttps://example.com/some/link?x=1 ")
	}
	return sb.String()
}

func BenchmarkChunk100KB(b *testing.B) {
	text := benchText(b, 100*1024)
	b.SetBytes(int64(len(text)))
	b.ReportAllocs()
	for b.Loop() {
		Chunk(text, 1000, 200)
	}
}

func BenchmarkChunk1MB(b *testing.B) {
	text := benchText(b, 1024*1024)
	b.SetBytes(int64(len(text)))
	b.ReportAllocs()
	for b.Loop() {
		Chunk(text, 1000, 200)
	}
}

func BenchmarkFirstChunk(b *testing.B) {
	text := benchText(b, 1024*1024)
	b.ReportAllocs()
	for b.Loop() {
		FirstChunk(text, 500, 1000)
	}
}

func BenchmarkSanitizeUnicode(b *testing.B) {
	text := benchText(b, 100*1024) + "\u0017"
	b.SetBytes(int64(len(text)))
	b.ReportAllocs()
	for b.Loop() {
		SanitizeUnicode(text)
	}
}

// checkChunks verifies what Chunk promises: each chunk is the text at its
// offset, chunks move forward, none is longer than chunkSize unless it is a
// single rune, and nothing but space is left between two chunks.
func checkChunks(t *testing.T, text string, chunkSize, chunkOverlap int) {
	t.Helper()
	chunks, offsets := chunkWithOffsets(text, chunkSize, chunkOverlap)
	clean := strings.TrimSpace(SanitizeUnicode(text))
	size := max(chunkSize, 2)
	if clean == "" {
		if len(chunks) != 0 {
			t.Fatalf("Chunk(%q, %d, %d): expected no chunk, got %q", text, chunkSize, chunkOverlap, chunks)
		}
		return
	}
	if got := Chunk(text, chunkSize, chunkOverlap); strings.Join(got, "\x00") != strings.Join(chunks, "\x00") {
		t.Fatalf("Chunk and chunkWithOffsets differ")
	}
	end := 0
	for i, c := range chunks {
		off := offsets[i]
		if c == "" || off+len(c) > len(clean) || clean[off:off+len(c)] != c {
			t.Fatalf("Chunk(%q, %d, %d): chunk %d %q is not the text at %d", text, chunkSize, chunkOverlap, i, c, off)
		}
		if len(c) > size && utf8.RuneCountInString(c) > 1 {
			t.Fatalf("Chunk(%q, %d, %d): chunk %d %q is %d bytes", text, chunkSize, chunkOverlap, i, c, len(c))
		}
		if i > 0 && off <= offsets[i-1] {
			t.Fatalf("Chunk(%q, %d, %d): chunk %d does not move forward", text, chunkSize, chunkOverlap, i)
		}
		if off > end && strings.TrimSpace(clean[end:off]) != "" {
			t.Fatalf("Chunk(%q, %d, %d): lost %q before chunk %d", text, chunkSize, chunkOverlap, clean[end:off], i)
		}
		end = max(end, off+len(c))
	}
	if end != len(clean) {
		t.Fatalf("Chunk(%q, %d, %d): lost the end %q", text, chunkSize, chunkOverlap, clean[end:])
	}
}

func TestChunkKeepsAllText(t *testing.T) {
	cases := []struct {
		text          string
		size, overlap int
	}{
		// text ending with a link
		{"Xem chi tiết tại https://example.com/abc", 60, 10},
		// link longer than chunkSize at the start
		{"https://example.com/aaaaaaaaaaaa/bbbbbbbbbb rest of text", 20, 5},
		// negative overlap
		{"aaaa bbbb cccc dddd eeee ffff gggg", 10, -10},
		// a chunk longer than the next step
		{"a\naa;aa;", 5, 1},
		{"Lopadotemachoselacho👋👋👋xyz", 21, 0},
		{"Điều này có thể là nguyên nhân", 20, 0},
		// runes longer than chunkSize
		{"👋👋👋", 2, 1},
	}
	for _, c := range cases {
		checkChunks(t, c.text, c.size, c.overlap)
	}

	for _, f := range []string{"./sample.md", "./sample02.md"} {
		data, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, size := range []int{50, 100, 300, 500, 800, 1000, 2000} {
			checkChunks(t, string(data), size, size/5)
		}
	}
}

func TestChunkExamples(t *testing.T) {
	cases := []struct {
		text          string
		size, overlap int
		expect        []string
	}{
		{"Xem chi tiết tại https://example.com/abc", 30, 5, []string{"Xem chi tiết tại ", "https://example.com/abc"}},
		{"aaaa bbbb cccc dddd eeee ffff", 10, -10, []string{"aaaa bbbb ", "cccc dddd ", "eeee ffff"}},
	}
	for _, c := range cases {
		got := Chunk(c.text, c.size, c.overlap)
		if strings.Join(got, "|") != strings.Join(c.expect, "|") {
			t.Errorf("Chunk(%q, %d, %d) = %q, expected %q", c.text, c.size, c.overlap, got, c.expect)
		}
	}
}

func TestFirstChunkLimits(t *testing.T) {
	cases := []struct {
		name     string
		text     string
		min, max int
		expected string
	}{
		{"text ends with a link", "Xem chi tiết tại https://example.com/abc", 10, 100, "Xem chi tiết tại https://example.com/abc"},
		{"link longer than max", "https://example.com/aaaaaaaaaaaa rest", 5, 10, "https://ex"},
		{"min above max", "aaaa bbbb cccc dddd eeee", 20, 5, "aaaa "},
		{"spaces between multi-byte runes", "ồồồồồồ ab ồồồồồồồồồồ", 5, 49, "ồồồồồồ ab "},
		{"rune longer than max", "👋👋", 1, 2, "👋"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := FirstChunk(tc.text, tc.min, tc.max); got != tc.expected {
				t.Errorf("expected %q, got %q", tc.expected, got)
			}
		})
	}
}

var randomPieces = []string{"a", "b", "h", "http://x.y/z", "https://ex.com/a/b?c=d", " ", ".", "\n", ";", ")", "đ", "👋", "word", "Lopadotemachoselacho", "tiếng Việt ", "\u0017", "\xff"}

func TestChunkRandom(t *testing.T) {
	r := rand.New(rand.NewSource(1))
	for range 50000 {
		var sb strings.Builder
		for n := r.Intn(40); n > 0; n-- {
			if r.Intn(60) == 0 {
				sb.WriteString("http://" + strings.Repeat("x", 1000+r.Intn(60)))
				continue
			}
			sb.WriteString(randomPieces[r.Intn(len(randomPieces))])
		}
		size := r.Intn(70) - 2
		if r.Intn(10) == 0 {
			size = r.Intn(1500)
		}
		checkChunks(t, sb.String(), size, r.Intn(size/2+5)-3)
	}
}

func FuzzChunk(f *testing.F) {
	f.Add("Click here: https://example.com/very/long for more.", 20, 5)
	f.Add("Xem chi tiết tại https://example.com/abc", 30, 5)
	f.Fuzz(func(t *testing.T, text string, size, overlap int) {
		checkChunks(t, text, size%300, overlap%300)
		if mx := size % 300; mx > 0 {
			min := overlap % 300
			got := FirstChunk(text, min, mx)
			if len(got) > mx && utf8.RuneCountInString(got) > 1 {
				t.Fatalf("FirstChunk(%q, %d, %d) = %q is too long", text, min, mx, got)
			}
		}
	})
}
