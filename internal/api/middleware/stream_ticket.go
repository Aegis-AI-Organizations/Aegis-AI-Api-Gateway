package middleware

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/Aegis-AI-Organizations/aegis-ai-api-gateway/internal/db"
)

const (
	StreamTicketPrefix = "aegis_sse_"
	StreamTicketTTL    = 30 * time.Second
	streamTicketKey    = "sse_ticket:"
)

// streamRoutes are the only route patterns on which ?ticket= may authenticate.
var streamRoutes = map[string]struct{}{
	"/api/scans/stream":       {},
	"/api/scans/:id/stream":   {},
	"/api/admin/teams/stream": {},
}

func isStreamRoute(fullPath string) bool {
	_, ok := streamRoutes[fullPath]
	return ok
}

func ticketRedisKey(ticket string) string {
	sum := sha256.Sum256([]byte(ticket))
	return streamTicketKey + hex.EncodeToString(sum[:])
}

// IssueStreamTicket stores accessToken under the hash of a fresh random ticket and returns the ticket.
func IssueStreamTicket(ctx context.Context, rdb *db.RedisClient, accessToken string) (string, error) {
	if rdb == nil || rdb.Client == nil {
		return "", errors.New("redis unavailable")
	}
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	ticket := StreamTicketPrefix + base64.RawURLEncoding.EncodeToString(raw)
	if err := rdb.Client.Set(ctx, ticketRedisKey(ticket), accessToken, StreamTicketTTL).Err(); err != nil {
		return "", err
	}
	return ticket, nil
}

// consumeStreamTicket atomically reads and deletes the ticket. It returns redis.Nil
// when the ticket is unknown, expired or already used, and another error when Redis fails.
func consumeStreamTicket(ctx context.Context, rdb *db.RedisClient, ticket string) (string, error) {
	if ticket == "" {
		return "", redis.Nil
	}
	if rdb == nil || rdb.Client == nil {
		return "", errors.New("redis unavailable")
	}
	token, err := rdb.Client.GetDel(ctx, ticketRedisKey(ticket)).Result()
	if err != nil {
		return "", err
	}
	if token == "" {
		return "", redis.Nil
	}
	return token, nil
}
