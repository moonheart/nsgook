package markdownviewer

import (
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"
)

func TestExtractHeadingsSkipsCodeBlocks(t *testing.T) {
	md := "# Intro\n\n```python\n# not a heading\n```\n\n## Details\n### Sub ###\n"
	got := ExtractHeadings(md)
	if len(got) != 3 {
		t.Fatalf("expected 3 headings, got %d: %+v", len(got), got)
	}
	if got[0].Level != 1 || got[0].Title != "Intro" {
		t.Fatalf("unexpected heading 0: %+v", got[0])
	}
	if got[2].Level != 3 || got[2].Title != "Sub" {
		t.Fatalf("unexpected heading 2: %+v", got[2])
	}
}

func TestConvertIPYNBAndMermaid(t *testing.T) {
	ipynb := `{
	  "metadata": {"language_info": {"name": "python"}},
	  "cells": [
	    {"cell_type": "markdown", "source": ["# Title\n", "Summary"]},
	    {"cell_type": "code", "source": "print(42)", "outputs": [
	      {"output_type": "stream", "text": ["42\n"]}
	    ]}
	  ]
	}`
	md, err := ConvertIPYNB([]byte(ipynb))
	if err != nil {
		t.Fatalf("ConvertIPYNB failed: %v", err)
	}
	if !strings.Contains(md, "# Title") || !strings.Contains(md, "```python\nprint(42)\n```") || !strings.Contains(md, "42") {
		t.Fatalf("unexpected ipynb markdown:\n%s", md)
	}

	mmd, lang := PrepareMarkdown("diagram.mmd", "flowchart LR\nA-->B\n")
	if lang != "mermaid" || !strings.HasPrefix(mmd, "```mermaid\n") {
		t.Fatalf("unexpected mermaid preparation: lang=%q md=%q", lang, mmd)
	}

	for _, src := range []string{
		"kanban\n  Todo\n    Preparing\n",
		"C4Context\n  title Sys\n",
		"architecture-beta\n  group api(cloud)[API]\n",
		"sankey-beta\nA,B,1\n",
	} {
		mmd2, lang2 := PrepareMarkdown("d.mmd", src)
		if lang2 != "mermaid" || !strings.HasPrefix(mmd2, "```mermaid\n") {
			t.Fatalf("expected mermaid wrapping for %q, got lang=%q md=%q", src, lang2, mmd2)
		}
	}
}

func TestDiagramThemeFollowsPalette(t *testing.T) {
	orange := core.RGB(0xed5b00)
	p := ui.Palette{
		Inset: core.RGB(0x101010), Text: core.RGB(0x202020), Muted: core.RGB(0x303030),
		Border: core.RGB(0x404040), Surface: core.RGB(0x505050), Raised: core.RGB(0x606060),
		Accent: orange, AccentFill: core.RGB(0x707070), Danger: core.RGB(0x808080),
		Up: core.RGB(0x909090), Warn: core.RGB(0xa0a0a0), Info: core.RGB(0xb0b0b0), Down: core.RGB(0xc0c0c0),
	}
	th := diagramTheme(p)
	if th.Accent != orange || th.Background != p.Inset || th.SurfaceAlt != p.Raised ||
		th.Series[0] != orange || th.Series[5] != p.Muted || th.Critical != p.Danger {
		t.Fatalf("diagram theme does not follow palette: %+v", th)
	}
}
