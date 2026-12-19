package tui

import (
	"fmt"
	"strings"
	"testing"

	"github.com/maoyeedy/gh-extensions/gh-gists/internal/domain"
)

// BenchmarkRenderPreviewPane measures one preview frame for a gist with a
// single 2000-line file. Every frame once re-assembled all 2000 code lines
// from both Update (maxPreviewOffset) and View although only the visible
// bodyH rows are shown; the assembly cache makes steady-state frames pay
// only the visible window.
func BenchmarkRenderPreviewPane(b *testing.B) {
	var content strings.Builder
	for i := range 500 {
		fmt.Fprintf(&content, "package item%d\n\nfunc Handler%d() string {\n\treturn \"value %d\"\n}\n\n", i, i, i)
	}
	svc := &fakeTUIService{
		gists: []domain.GistRow{
			{
				ID:              "big",
				PrimaryFilename: "big.go",
				Public:          true,
				FileCount:       1,
				Files: []domain.GistFile{
					{
						Filename: "big.go",
						Language: "Go",
						Size:     int64(content.Len()),
						Content:  content.String(),
					},
				},
			},
		},
	}
	m := newLoadedModel(b, svc, 120, 40)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m.renderPreviewPane(60, 30)
	}
}
