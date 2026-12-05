package ccds

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// Anthropic Messages API (/v1/messages) over the same `claude -p` runner.
// claude runs with no tools, so requested tools are ignored: replies are text
// (plus thinking), and tool_use / tool_result history is passed as text.

// messagesText flattens Anthropic content (a string or an array of blocks).
func messagesText(raw json.RawMessage) string {
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return s
	}
	var blocks []struct {
		Type    string          `json:"type"`
		Text    string          `json:"text"`
		Name    string          `json:"name"`
		Input   json.RawMessage `json:"input"`
		Content json.RawMessage `json:"content"`
		IsError bool            `json:"is_error"`
	}
	if json.Unmarshal(raw, &blocks) != nil {
		return ""
	}
	var parts []string
	for _, b := range blocks {
		switch b.Type {
		case "text":
			parts = append(parts, b.Text)
		case "tool_use":
			parts = append(parts, fmt.Sprintf("[tool call %s: %s]", b.Name, strings.TrimSpace(string(b.Input))))
		case "tool_result":
			label := "[tool result]"
			if b.IsError {
				label = "[tool error]"
			}
			parts = append(parts, label+"\n"+messagesText(b.Content))
		case "image", "document":
			parts = append(parts, "["+b.Type+" omitted]")
		}
	}
	return strings.Join(parts, "\n")
}

// anthropicMessages converts system + messages into the chat form buildPrompt takes.
func anthropicMessages(system, raw json.RawMessage) ([]message, error) {
	msgs, err := parseMessages(raw)
	if err != nil {
		return nil, err
	}
	out := make([]message, 0, len(msgs)+1)
	if sys := messagesText(system); sys != "" {
		out = append(out, message{Role: "system", Content: marshal(sys)})
	}
	for _, m := range msgs {
		out = append(out, message{Role: m.Role, Content: marshal(messagesText(m.Content))})
	}
	return out, nil
}

func stopReason(finish string) string {
	if finish == "length" {
		return "max_tokens"
	}
	return "end_turn"
}

func (s *server) handleMessages(w http.ResponseWriter, r *http.Request, cid string, start time.Time, req *chatRequest) error {
	msgs, err := anthropicMessages(req.System, req.Messages)
	if err != nil {
		return err
	}
	system, prompt, err := buildPrompt(msgs)
	if err != nil {
		return err
	}
	reqModel := orDefault(req.Model, "deepseek-chat")
	claudeModel := mapModel(reqModel, s.cfg.chat, s.cfg.reasoner)
	args := claudeArgs(claudeModel, system, req.Stream)
	s.logger.Info("ccds model", "id", cid, "api", "messages", "model", reqModel, "claude", claudeModel, "stream", req.Stream)
	s.logger.Debug("ccds command", "id", cid, "cmd", shellJoin(append([]string{s.claude.bin}, args...)))
	msgID := "msg_" + strings.TrimPrefix(cid, "chatcmpl-")

	if req.Stream {
		s.streamMessages(w, r, cid, msgID, reqModel, args, prompt, start)
		return nil
	}
	text, usage, err := s.claude.runBlocking(r.Context(), args, prompt)
	if err != nil {
		return err
	}
	s.logger.Info("ccds response", "id", cid, "elapsed", fmt.Sprintf("%.1fs", time.Since(start).Seconds()), "usage", toUsage(usage))
	s.logger.Debug("ccds response text", "id", cid, "text", text)
	writeJSON(w, 200, map[string]any{
		"id": msgID, "type": "message", "role": "assistant", "model": reqModel,
		"content":     []map[string]string{{"type": "text", "text": text}},
		"stop_reason": "end_turn", "stop_sequence": nil,
		"usage": usage, // claudeUsage already uses the Messages field names
	})
	return nil
}

func (s *server) streamMessages(w http.ResponseWriter, r *http.Request, cid, msgID, reqModel string, args []string, prompt string, start time.Time) {
	elapsed := func() string { return fmt.Sprintf("%.1fs", time.Since(start).Seconds()) }
	fail := func(err error) {
		s.logger.Warn("ccds error", "id", cid, "elapsed", elapsed(), "error", err)
		writeError(w, err)
	}
	stream, err := s.claude.startStream(r.Context(), args, prompt)
	if err != nil {
		fail(err)
		return
	}
	defer stream.close()
	// Wait for the first event before sending 200, so startup failures still get a real status code.
	first, err := stream.next()
	if err != nil {
		fail(err)
		return
	}

	h := w.Header()
	h.Set("Content-Type", "text/event-stream")
	h.Set("Cache-Control", "no-cache")
	h.Set("Connection", "close")
	w.WriteHeader(200)
	rc := http.NewResponseController(w)
	send := func(event string, v map[string]any) error {
		v["type"] = event
		if _, err := fmt.Fprintf(w, "event: %s\ndata: %s\n\n", event, marshal(v)); err != nil {
			return err
		}
		return rc.Flush()
	}

	index, open := -1, ""
	closeBlock := func() error {
		if open == "" {
			return nil
		}
		open = ""
		return send("content_block_stop", map[string]any{"index": index})
	}
	// ensure opens a block of kind ("text" or "thinking") unless one is open.
	ensure := func(kind string) error {
		if open == kind {
			return nil
		}
		if err := closeBlock(); err != nil {
			return err
		}
		index++
		open = kind
		return send("content_block_start", map[string]any{"index": index, "content_block": map[string]string{"type": kind, kind: ""}})
	}
	var content, reasoning strings.Builder
	emit := func(ev streamEvent) error {
		switch ev.kind {
		case eventContent:
			content.WriteString(ev.text)
			if err := ensure("text"); err != nil {
				return err
			}
			return send("content_block_delta", map[string]any{"index": index, "delta": map[string]string{"type": "text_delta", "text": ev.text}})
		case eventReasoning:
			reasoning.WriteString(ev.text)
			if err := ensure("thinking"); err != nil {
				return err
			}
			return send("content_block_delta", map[string]any{"index": index, "delta": map[string]string{"type": "thinking_delta", "thinking": ev.text}})
		default:
			s.logger.Info("ccds response", "id", cid, "elapsed", elapsed(), "finish", ev.finish, "usage", toUsage(ev.usage))
			// A message with no blocks is rejected by clients as empty.
			if index < 0 {
				if err := ensure("text"); err != nil {
					return err
				}
			}
			if err := closeBlock(); err != nil {
				return err
			}
			if err := send("message_delta", map[string]any{
				"delta": map[string]any{"stop_reason": stopReason(ev.finish), "stop_sequence": nil},
				"usage": ev.usage,
			}); err != nil {
				return err
			}
			return send("message_stop", map[string]any{})
		}
	}

	err = send("message_start", map[string]any{"message": map[string]any{
		"id": msgID, "type": "message", "role": "assistant", "model": reqModel,
		"content": []any{}, "stop_reason": nil, "stop_sequence": nil,
		"usage": claudeUsage{},
	}})
	if err == nil {
		err = emit(first)
	}
	for err == nil {
		var ev streamEvent
		if ev, err = stream.next(); err == nil {
			err = emit(ev)
		}
	}
	text := content.String()
	if reasoning.Len() > 0 {
		text = "<reasoning>\n" + reasoning.String() + "\n</reasoning>\n" + text
	}
	var ae *apiError
	switch {
	case errors.Is(err, io.EOF):
		s.logger.Info("ccds stream done", "id", cid, "elapsed", elapsed())
	case r.Context().Err() != nil || !errors.As(err, &ae):
		s.logger.Info("ccds stream client disconnected", "id", cid, "elapsed", elapsed())
	default:
		s.logger.Info(fmt.Sprintf("ccds stream error %d: %s", ae.status, ae.message), "id", cid, "elapsed", elapsed())
		send("error", map[string]any{"error": map[string]string{"type": ae.etype, "message": ae.message}})
	}
	s.logger.Debug("ccds stream text", "id", cid, "text", text)
}
