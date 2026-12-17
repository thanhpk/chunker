# Chunker

Break text into small chunks

## Installation

To use this library in your Go project, you can use `go get`:

```bash
go get github.com/thanhpk/chunker
```

## Usage

`Chunk` takes a text, a chunk size and a chunk overlap, and returns a slice of strings.

- Sizes are counted in **bytes** of UTF-8, not in characters: a Vietnamese letter such as `ồ` takes 3 bytes, an emoji 4.
- A chunk is at most `chunkSize` bytes. It is cut after a sentence end (`.`, `;`, newline) or a space when it can, and not inside an `http(s)` link when it can avoid it.
- Consecutive chunks overlap by roughly `chunkOverlap` bytes; more when a link or a long word moves a break point.
- Every non-space character of the text is in at least one chunk.
- Invalid or unprintable characters are removed, and the text is trimmed.

```go
package main

import (
	"fmt"
	"github.com/thanhpk/chunker"
)

func main() {
	text := "word1 word2 word3 word4 word5 word6 word7 word8 word9 word10 word11 word12"
	chunkSize := 20   // bytes
	chunkOverlap := 6 // bytes

	chunks := chunker.Chunk(text, chunkSize, chunkOverlap)
	for i, chunk := range chunks {
		fmt.Printf("Chunk %d: %q\n", i+1, chunk)
	}
}
```

### Output

```
Chunk 1: "word1 word2 word3 "
Chunk 2: "word3 word4 word5 "
Chunk 3: "word5 word6 word7 "
Chunk 4: "word7 word8 word9 "
Chunk 5: "word9 word10 word11 "
Chunk 6: "word11 word12"
```

`FirstChunk(text, minSize, maxSize)` returns only the first chunk, cut past `minSize` bytes when a break point allows it.

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.
