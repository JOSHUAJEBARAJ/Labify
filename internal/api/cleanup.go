package api

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"time"
)

const (
	sessionTTL      = 24 * time.Hour
	cleanupInterval = 5 * time.Minute
)

func (s *Server) RunCleanup(ctx context.Context) {

	ticker := time.NewTicker(cleanupInterval)
	defer ticker.Stop()

	log.Println("[CLEANUP] Background worker started")

	// Run once when the server starts
	s.cleanupExpiredSessions(ctx)

	for {
		select {
		case <-ctx.Done():
			return

		case <-ticker.C:
			s.cleanupExpiredSessions(ctx)
		}
	}
}

func (s *Server) cleanupExpiredSessions(
	ctx context.Context,
) {

	sessions, err := s.store.ListSessions(ctx)
	if err != nil {
		log.Printf("[CLEANUP] List sessions: %v", err)
		return
	}

	for _, session := range sessions {

		if session.CreatedAt.IsZero() {
			continue
		}

		if time.Since(session.CreatedAt) < sessionTTL {
			continue
		}

		s.deleteExpiredSession(ctx, session.ID)
	}
}

func (s *Server) deleteExpiredSession(
	ctx context.Context,
	sessionID string,
) {

	s.validationMu.Lock()
	defer s.validationMu.Unlock()

	snapshot, err := s.store.LoadSession(ctx, sessionID)

	if errors.Is(err, sql.ErrNoRows) {
		return
	}

	if err != nil {
		log.Printf("[CLEANUP] Load session: %v", err)
		return
	}

	if snapshot.CreatedAt.IsZero() ||
		time.Since(snapshot.CreatedAt) < sessionTTL {
		return
	}

	log.Printf("[CLEANUP] Expiring lab: %s", sessionID)

	deleteCtx, cancel := context.WithTimeout(
		ctx,
		30*time.Second,
	)

	err = s.manager.Delete(deleteCtx, snapshot.SpriteName)

	cancel()

	if err != nil {
		log.Printf("[CLEANUP] Delete Sprite: %v", err)
		return
	}

	saveCtx, saveCancel := context.WithTimeout(
		ctx,
		5*time.Second,
	)
	defer saveCancel()

	if err := s.store.DeleteSession(saveCtx, sessionID); err != nil {
		log.Printf("[CLEANUP] Delete session: %v", err)
		return
	}

	log.Printf("[CLEANUP] Lab removed: %s", sessionID)
}
