package converter

import (
	"fmt"

	"github.com/bmaupin/go-epub"
)

func ToEPUB(content string, title string) string {
	e := epub.NewEpub(title)
	e.AddSection(content, title, "", "")
	filename := fmt.Sprintf("%s.epub", sanitizeFilename(title))
	e.Write(filename)
	return filename
}

func sanitizeFilename(s string) string {
	// replace spaces, etc.
	return s
}
