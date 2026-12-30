package api

import (
	"bytes"
	"context"
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/coder/websocket"
)

func (s *Server) handleEcho(
	w http.ResponseWriter,
	r *http.Request,
) {

	conn, err := websocket.Accept(w, r, nil)
	if err != nil {
		log.Printf("[WS] Upgrade failed: %v", err)
		return
	}

	defer conn.CloseNow()

	ctx := r.Context()

	for {
		messageType, data, err := conn.Read(ctx)
		if err != nil {
			return
		}

		if err := conn.Write(ctx, messageType, data); err != nil {
			return
		}
	}
}

func (s *Server) handleTerminal(
	w http.ResponseWriter,
	r *http.Request,
) {

	snapshot, ok := s.loadOwnedSession(w, r)
	if !ok {
		return
	}

	conn, err := websocket.Accept(w, r, nil)
	if err != nil {
		log.Printf("[WS] Upgrade failed: %v", err)
		return
	}
	defer conn.CloseNow()

	ctx, cancel := context.WithTimeout(
		context.Background(),
		30*time.Minute,
	)
	defer cancel()

	query := r.URL.Query()
	rows, _ := strconv.Atoi(query.Get("rows"))
	cols, _ := strconv.Atoi(query.Get("cols"))
	if !validTerminalSize(rows, cols) {
		rows, cols = 24, 80
	}
	cmd, err := s.manager.TerminalCommand(snapshot.SpriteName, rows, cols)
	if err != nil {
		log.Printf("[TERMINAL] %v", err)
		return
	}

	output := websocket.NetConn(ctx, conn, websocket.MessageBinary)
	conn.SetReadLimit(64 * 1024)
	cmd.Stdout = output
	cmd.Stderr = output
	cmd.Stdin = &terminalInput{ctx: ctx, conn: conn, cancel: cancel, resize: cmd.Resize}
	if err := cmd.RunStreaming(ctx); err != nil {
		log.Printf("[TERMINAL] Session ended: %v", err)
	}
}

func validTerminalSize(rows, cols int) bool {
	return rows >= 1 && rows <= 500 && cols >= 2 && cols <= 1000
}

// The Sprite SDK reads stdin as a byte stream. Handle resize frames separately
// and preserve any pasted input that spans multiple reads.
type terminalInput struct {
	ctx     context.Context
	conn    *websocket.Conn
	cancel  context.CancelFunc
	resize  func(rows, cols int) error
	pending bytes.Reader
}

func (in *terminalInput) Read(p []byte) (int, error) {
	for in.pending.Len() == 0 {
		kind, data, err := in.conn.Read(in.ctx)
		if err != nil {
			in.cancel()
			return 0, err
		}
		if kind == websocket.MessageBinary {
			in.pending.Reset(data)
			continue
		}

		var size struct{ Rows, Cols int }
		if json.Unmarshal(data, &size) == nil && validTerminalSize(size.Rows, size.Cols) {
			if err := in.resize(size.Rows, size.Cols); err != nil {
				log.Printf("[TERMINAL] Resize failed: %v", err)
			}
		}
	}
	return in.pending.Read(p)
}
