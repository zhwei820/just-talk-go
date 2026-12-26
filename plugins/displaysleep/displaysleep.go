// Package displaysleep turns the display off with Cmd+L while the system
// stays awake (macOS only).
package displaysleep

import (
	"context"
	"log/slog"
	"os/exec"
	"runtime"
	"time"

	"github.com/c/just-talk-go/engine"
	"github.com/c/just-talk-go/hotkey"
)

var combo = hotkey.Combo{Mods: hotkey.ModSuper, Key: hotkey.KeyL}

// Any key event wakes the display, so wait until the rest of the combo has
// been released too.
const releaseDelay = 500 * time.Millisecond

type Plugin struct {
	env    engine.PluginEnv
	logger *slog.Logger
}

func NewDisplaySleepPlugin() *Plugin { return &Plugin{} }

func (p *Plugin) Name() string    { return "displaysleep" }
func (p *Plugin) Version() string { return "0.1.0" }

func (p *Plugin) Init(env engine.PluginEnv) error {
	p.env = env
	p.logger = env.Logger()
	if runtime.GOOS != "darwin" {
		return nil
	}
	if err := env.RegisterHotkeyWithOptions(combo, hotkey.RegisterOptions{Suppress: true}, p.onHotkey); err != nil {
		p.logger.Warn("display sleep hotkey unavailable", "error", err)
		return nil
	}
	p.logger.Info("display sleep hotkey registered", "combo", combo)
	return nil
}

func (p *Plugin) Start(ctx context.Context) error {
	<-ctx.Done()
	return ctx.Err()
}

func (p *Plugin) Stop() error { return nil }

func (p *Plugin) onHotkey(evt hotkey.Event) {
	if evt.Type != hotkey.KeyUp {
		return
	}
	time.AfterFunc(releaseDelay, func() {
		out, err := exec.CommandContext(p.env.Engine().Context(), "/usr/bin/pmset", "displaysleepnow").CombinedOutput()
		if err != nil {
			p.logger.Warn("display sleep failed", "error", err, "output", string(out))
			return
		}
		p.logger.Info("display put to sleep")
	})
}
