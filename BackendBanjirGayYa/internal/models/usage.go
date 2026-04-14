package models

import "time"

// UsageTracking tracks per-IP request counts for the freemium gate.
type UsageTracking struct {
	ID            int64     `db:"id"`
	IPAddress     string    `db:"ip_address"`
	RequestCount  int       `db:"request_count"`
	LastRequestAt time.Time `db:"last_request_at"`
}

// Payment records a Midtrans transaction.
type Payment struct {
	ID        int64     `db:"id"`
	SessionID string    `db:"session_id"`
	Amount    int64     `db:"amount"` // in IDR
	Status    string    `db:"status"` // "pending" | "paid" | "failed"
	CreatedAt time.Time `db:"created_at"`
}
