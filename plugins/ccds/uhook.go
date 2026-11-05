package ccds

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
)

const uhookMaxBytes = 64 << 10

var jwtRe = regexp.MustCompile(`^[\w-]+\.[\w-]+\.[\w-]+$`)

// handleUhookToken stores the uhook-v2 JWT the browser extension scrapes from
// the site's localStorage, so local scripts can call the uhook API.
func (s *server) handleUhookToken(w http.ResponseWriter, r *http.Request) error {
	if err := s.checkVaultAuth(r); err != nil {
		return err
	}
	var req struct {
		Token string `json:"token"`
	}
	raw, err := io.ReadAll(io.LimitReader(r.Body, uhookMaxBytes))
	if err != nil {
		return newAPIError(400, "read body: "+err.Error())
	}
	if json.Unmarshal(raw, &req) != nil || !jwtRe.MatchString(req.Token) {
		return newAPIError(400, "token (JWT) is required")
	}
	if err := writeUhookToken(req.Token); err != nil {
		return err
	}
	s.logger.Info("uhook token saved")
	writeJSON(w, 200, map[string]bool{"ok": true})
	return nil
}

func writeUhookToken(token string) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	dir := filepath.Join(home, ".config", "uhook")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	file := filepath.Join(dir, "token")
	tmp := file + ".tmp"
	if err := os.WriteFile(tmp, []byte(token), 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, file)
}
