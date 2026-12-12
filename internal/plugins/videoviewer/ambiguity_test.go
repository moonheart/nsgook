package videoviewer

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"nsgook/internal/plugins/textviewer"
	"nsgook/internal/viewer"
)

func TestRejectContentForTypeScript(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"app.ts", "module.mts"} {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte("export const answer: number = 42\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		if !(Plugin{}).RejectContent(p) {
			t.Fatalf("expected %s to be rejected as video", name)
		}
	}
}

func TestRejectContentKeepsTransportStream(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "clip.ts")
	buf := bytes.Repeat([]byte{0x00}, 188*4)
	for i := 0; i < 4; i++ {
		buf[i*188] = 0x47
	}
	if err := os.WriteFile(p, buf, 0o644); err != nil {
		t.Fatal(err)
	}
	if (Plugin{}).RejectContent(p) {
		t.Fatal("expected the transport stream to stay with the video viewer")
	}
}

func TestRejectContentLeavesOtherExtensions(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "notes.mp4")
	if err := os.WriteFile(p, []byte("plain text"), 0o644); err != nil {
		t.Fatal(err)
	}
	if (Plugin{}).RejectContent(p) {
		t.Fatal("only .ts and .mts are content-disambiguated")
	}
}

func TestHasTransportSync(t *testing.T) {
	for _, packetSize := range []int{188, 192, 204} {
		buf := bytes.Repeat([]byte{0x00}, packetSize*4)
		for i := 0; i < 4; i++ {
			buf[i*packetSize+4] = 0x47
		}
		if !hasTransportSync(buf) {
			t.Fatalf("expected %d-byte packets to be recognized", packetSize)
		}
	}
	if hasTransportSync([]byte("export const answer = 42\n")) {
		t.Fatal("plain text must not look like a transport stream")
	}
}

func TestFindMatchUsesContentForAmbiguousExtension(t *testing.T) {
	dir := t.TempDir()
	textPath := filepath.Join(dir, "app.ts")
	if err := os.WriteFile(textPath, []byte("const answer: number = 42\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	videoPath := filepath.Join(dir, "clip.ts")
	buf := bytes.Repeat([]byte{0x00}, 188*4)
	for i := 0; i < 4; i++ {
		buf[i*188] = 0x47
	}
	if err := os.WriteFile(videoPath, buf, 0o644); err != nil {
		t.Fatal(err)
	}

	reg := viewer.NewRegistry(nil, textviewer.New(), Plugin{})
	if got := reg.FindMatch(textPath); got.ID() != "textviewer" {
		t.Fatalf("expected the text viewer for TypeScript, got %s", got.ID())
	}
	if got := reg.FindMatch(videoPath); got.ID() != "videoviewer" {
		t.Fatalf("expected the video viewer for a transport stream, got %s", got.ID())
	}
}
