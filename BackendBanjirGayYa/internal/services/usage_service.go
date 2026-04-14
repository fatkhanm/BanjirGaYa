package services

import (
	"context"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// UsageService checks and records per-IP usage for the freemium gate.
type UsageService struct {
	db        *pgxpool.Pool
	freeLimit int
}

func NewUsageService(db *pgxpool.Pool, freeLimit int) *UsageService {
	return &UsageService{db: db, freeLimit: freeLimit}
}

// UsageStatus holds the current usage state for an IP.
type UsageStatus struct {
	RequestCount  int `json:"request_count"`
	FreeLimit     int `json:"free_limit"`
	FreeRemaining int `json:"free_remaining"`
}

// GetStatus returns the current usage status for the given IP.
func (s *UsageService) GetStatus(ctx context.Context, ip string) UsageStatus {
	if s.db == nil {
		return UsageStatus{RequestCount: 0, FreeLimit: s.freeLimit, FreeRemaining: s.freeLimit}
	}

	var count int
	err := s.db.QueryRow(ctx, `
		SELECT request_count FROM usage_tracking WHERE ip_address = $1
	`, ip).Scan(&count)
	if err == pgx.ErrNoRows {
		count = 0
	} else if err != nil {
		slog.Warn("usage: failed to get status", "ip", ip, "error", err)
		return UsageStatus{RequestCount: 0, FreeLimit: s.freeLimit, FreeRemaining: s.freeLimit}
	}

	slog.Info("total usage", count)

	remaining := s.freeLimit - count
	if remaining < 0 {
		remaining = 0
	}
	return UsageStatus{RequestCount: count, FreeLimit: s.freeLimit, FreeRemaining: remaining}
}

// CheckAndIncrement checks whether the IP is allowed a free request and
// increments the counter only if allowed. Returns true if the request is allowed.
func (s *UsageService) CheckAndIncrement(ctx context.Context, ip string) (bool, error) {
	if s.db == nil {
		// No DB configured — allow all (graceful degradation)
		return true, nil
	}

	tx, err := s.db.Begin(ctx)
	if err != nil {
		slog.Warn("usage: failed to begin transaction", "error", err)
		return true, nil // Graceful degradation
	}
	defer tx.Rollback(ctx)

	var count int
	err = tx.QueryRow(ctx, `
		SELECT request_count FROM usage_tracking WHERE ip_address = $1 FOR UPDATE
	`, ip).Scan(&count)
	if err == pgx.ErrNoRows {
		count = 0
	} else if err != nil {
		slog.Warn("usage: failed to query count", "ip", ip, "error", err)
		return true, nil // Graceful degradation
	}

	if count >= s.freeLimit {
		slog.Info("usage: free limit reached", "ip", ip, "count", count, "limit", s.freeLimit)
		return false, nil
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO usage_tracking (ip_address, request_count, last_request_at)
		VALUES ($1, 1, NOW())
		ON CONFLICT (ip_address) DO UPDATE
		SET request_count = usage_tracking.request_count + 1,
		    last_request_at = NOW()
	`, ip)
	if err != nil {
		slog.Warn("usage: failed to increment count", "ip", ip, "error", err)
		return true, nil // Graceful degradation
	}

	if err := tx.Commit(ctx); err != nil {
		slog.Warn("usage: failed to commit", "error", err)
		return true, nil
	}

	slog.Info("usage: request allowed", "ip", ip, "new_count", count+1, "limit", s.freeLimit)
	return true, nil
}

func (s *UsageService) Decrease(ctx context.Context, ip string) (bool, error) {
	if s.db == nil {
		// No DB configured — allow all (graceful degradation)
		return true, nil
	}

	tx, err := s.db.Begin(ctx)
	if err != nil {
		slog.Warn("usage: failed to begin transaction", "error", err)
		return true, nil // Graceful degradation
	}
	defer tx.Rollback(ctx)

	_, err = tx.Exec(ctx, `
		INSERT INTO usage_tracking (ip_address, request_count, last_request_at)
		VALUES ($1, 1, NOW())
		ON CONFLICT (ip_address) DO UPDATE
		SET request_count = usage_tracking.request_count - 1,
		    last_request_at = NOW()
	`, ip)
	if err != nil {
		slog.Warn("usage: failed to decrease count", "ip", ip, "error", err)
		return true, nil // Graceful degradation
	}

	if err := tx.Commit(ctx); err != nil {
		slog.Warn("usage: failed to commit", "error", err)
		return true, nil
	}

	return true, nil
}
