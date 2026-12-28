package api

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"net/http"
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

	sessionID := r.PathValue("id")

	snapshot, err := s.store.LoadSession(
		r.Context(),
		sessionID,
	)

	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "Session not found", http.StatusNotFound)
		return
	}

	if err != nil {
		http.Error(w, "Failed to load session",
			http.StatusInternalServerError)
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

	stream := websocket.NetConn(
		ctx,
		conn,
		websocket.MessageBinary,
	)

	conn.SetReadLimit(64 * 1024)

	defer stream.Close()

	err = s.manager.OpenTerminal(
		ctx,
		snapshot.SpriteName,
		stream,
		stream,
		24,
		80,
	)

	if err != nil {
		log.Printf("[TERMINAL] Session ended: %v", err)
	}
}
