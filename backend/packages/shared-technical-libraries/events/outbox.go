package events

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"github.com/bavoo/bavoo/packages/shared-technical-libraries/id"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
)

type Envelope struct {
	EventID       string          `json:"event_id"`
	EventType     string          `json:"event_type"`
	OccurredAt    time.Time       `json:"occurred_at"`
	CorrelationID string          `json:"correlation_id"`
	Producer      string          `json:"producer"`
	Version       string          `json:"version"`
	Payload       json.RawMessage `json:"payload"`
}

func EnsureStream(ctx context.Context, nc *nats.Conn) (jetstream.JetStream, error) {
	js, err := jetstream.New(nc)
	if err != nil {
		return nil, err
	}
	_, err = js.CreateOrUpdateStream(ctx, jetstream.StreamConfig{
		Name:      "BAVOO_EVENTS",
		Subjects:  []string{"bavoo.events.>"},
		Retention: jetstream.LimitsPolicy,
		MaxAge:    7 * 24 * time.Hour,
	})
	if err != nil {
		return nil, fmt.Errorf("create stream: %w", err)
	}
	return js, nil
}

// EnqueueOutbox inserts a domain event into the service's transactional outbox table.
func EnqueueOutbox(ctx context.Context, tx pgx.Tx, producer, eventType, correlationID string, payload any) error {
	rawPayload, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	eventID := id.NewV7()
	env := Envelope{
		EventID:       eventID.String(),
		EventType:     eventType,
		OccurredAt:    time.Now().UTC(),
		CorrelationID: correlationID,
		Producer:      producer,
		Version:       "1.0",
		Payload:       rawPayload,
	}
	rawEnv, err := json.Marshal(env)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO outbox_events (id, event_type, subject, payload, created_at)
		VALUES ($1, $2, $3, $4, NOW())
	`, eventID, eventType, "bavoo.events."+eventType, rawEnv)
	return err
}

func StartOutboxRelay(ctx context.Context, pool *pgxpool.Pool, js jetstream.JetStream, log *slog.Logger) {
	ticker := time.NewTicker(500 * time.Millisecond)
	go func() {
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				flushOutbox(ctx, pool, js, log)
			}
		}
	}()
}

func flushOutbox(ctx context.Context, pool *pgxpool.Pool, js jetstream.JetStream, log *slog.Logger) {
	rows, err := pool.Query(ctx, `
		SELECT id, subject, payload
		FROM outbox_events
		WHERE published_at IS NULL
		ORDER BY created_at ASC
		LIMIT 50
	`)
	if err != nil {
		return
	}
	defer rows.Close()

	type row struct {
		id      string
		subject string
		payload []byte
	}
	var batch []row
	for rows.Next() {
		var r row
		if err := rows.Scan(&r.id, &r.subject, &r.payload); err == nil {
			batch = append(batch, r)
		}
	}
	for _, r := range batch {
		_, err := js.Publish(ctx, r.subject, r.payload, jetstream.WithMsgID(r.id))
		if err != nil {
			log.Warn("outbox_publish_failed", "event_id", r.id, "err", err)
			continue
		}
		_, _ = pool.Exec(ctx, `UPDATE outbox_events SET published_at = NOW() WHERE id = $1`, r.id)
	}
}
