package printer

import (
	"bytes"
	"io"
	"regexp"

	duplerrors "github.com/LarsArtmann/art-dupl/errors"
	"github.com/LarsArtmann/art-dupl/syntax"
	errorfamily "github.com/larsartmann/go-error-family"
)

func findLineBeg(file []byte, index int) int {
	for i := index; i >= 0; i-- {
		if file[i] == '\n' {
			return i + 1
		}
	}

	return 0
}

func extractContent(fileInfo *FileInfo, nstart, nend *syntax.Node) []byte {
	var content []byte

	start := findLineBeg(fileInfo.Content, int(nstart.Pos))

	fileLen := len(fileInfo.Content)
	if start > fileLen {
		start = fileLen
	}

	startPos := min(int(nstart.Pos), fileLen)
	endPos := min(int(nend.End), fileLen)

	if startPos < endPos {
		if start < startPos {
			content = append(
				toWhitespace(fileInfo.Content[start:startPos]),
				fileInfo.Content[startPos:endPos]...,
			)
		} else {
			content = fileInfo.Content[startPos:endPos]
		}
	}

	return deindent(content)
}

func toWhitespace(str []byte) []byte {
	var out []byte

	for _, c := range bytes.Runes(str) {
		if c == '\t' {
			out = append(out, '\t')
		} else {
			out = append(out, ' ')
		}
	}

	return out
}

func deindent(block []byte) []byte {
	min := findMinIndent(block)
	if min == 0 {
		return block
	}

	return stripIndent(block, min)
}

// findMinIndent finds the minimum tab indentation in the block.
func findMinIndent(block []byte) int {
	const maxVal = 99

	min := maxVal

	re := regexp.MustCompile(`(^|\n)(\t*)\S`)
	for _, line := range re.FindAllSubmatch(block, -1) {
		indent := line[2]
		if len(indent) < min {
			min = len(indent)
		}
	}

	if min == maxVal {
		return 0
	}

	return min
}

// stripIndent removes the given number of tabs from each line.
func stripIndent(block []byte, indentCount int) []byte {
	if indentCount <= 0 || len(block) == 0 {
		return block
	}

	if indentCount >= len(block) {
		return block
	}

	block = block[indentCount:]

	for i := 0; i < len(block); i++ {
		if block[i] != '\n' || i == len(block)-1 {
			continue
		}
		// Bounds check before slicing
		if i+1+indentCount > len(block) {
			continue
		}

		if canStripTabs(block, i+1, indentCount) {
			block = append(block[:i+1], block[i+1+indentCount:]...)
		}
	}

	return block
}

// canStripTabs checks if there are enough tabs to strip at the given position.
func canStripTabs(block []byte, start, count int) bool {
	end := min(count, len(block)-start)
	for j := range end {
		if block[start+j] != '\t' {
			return false
		}
	}

	return true
}

// writeFormattedOutput writes data to the writer, annotating write errors
// with a coded infrastructure error.
func writeFormattedOutput(w io.Writer, data []byte, formatName string) error {
	if _, err := w.Write(data); err != nil {
		return duplerrors.Annotatef(err, errorfamily.Infrastructure, "report.write", "write %s", formatName)
	}

	return nil
}
