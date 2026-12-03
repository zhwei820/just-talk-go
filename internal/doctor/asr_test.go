package doctor

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/c/just-talk-go/config"
)

func TestASRConfigCheckSherpaModel(t *testing.T) {
	dir := t.TempDir()
	cfg := &config.Config{}
	cfg.Voice.Provider = "sherpa"
	cfg.Voice.SherpaModelDir = dir

	if c := asrConfigCheck(cfg); c.OK || !strings.Contains(c.Detail, dir) {
		t.Fatalf("missing model: got %+v", c)
	}
	if err := os.WriteFile(filepath.Join(dir, "tokens.txt"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if c := asrConfigCheck(cfg); !c.OK {
		t.Fatalf("present model: got %+v", c)
	}
}
