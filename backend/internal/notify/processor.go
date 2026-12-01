package notify

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	maxAttempts = 3
	claimLease  = 2 * time.Minute
	// Resend keeps idempotency keys for 24h
	idempotencyWindow = 23 * time.Hour
)

var retryDelays = [...]time.Duration{30 * time.Second, 2 * time.Minute}

const due = `status IN ('pending', 'sending') AND next_attempt_at <= now()`

type Job struct {
	ID             string
	SubscriptionID string
	Attempt        int
	Email          Email
}

func (j Job) Key() string { return "notification-" + j.ID }

// It may already have been sent, so never retry with a new key.
func cancelAsUncertain(ctx context.Context, tx pgx.Tx, subscriptionID string) error {
	_, err := tx.Exec(ctx, `UPDATE subscriptions SET status = 'cancelled', completed_at = now(),
		cancellation_reason = 'delivery_uncertain' WHERE id = $1 AND status = 'active'`, subscriptionID)
	return err
}

func ClaimNext(ctx context.Context, db *pgxpool.Pool) (job *Job, found bool, err error) {
	err = pgx.BeginFunc(ctx, db, func(tx pgx.Tx) error {
		var j Job
		err := tx.QueryRow(ctx, `SELECT id, subscription_id FROM notifications WHERE `+due+`
			ORDER BY next_attempt_at LIMIT 1`).Scan(&j.ID, &j.SubscriptionID)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		found = true

		// lock order is subscription, then job (avoids deadlocks)
		var subscriptionStatus, itemID string
		if err := tx.QueryRow(ctx, `SELECT status, item_id FROM subscriptions WHERE id = $1 FOR UPDATE`,
			j.SubscriptionID).Scan(&subscriptionStatus, &itemID); err != nil {
			return err
		}
		var status string
		var attempts, version int
		var uncertain bool
		var firstAttempt *time.Time
		err = tx.QueryRow(ctx, `
			SELECT status, attempts, item_version, delivery_uncertain, first_attempt_at, email_payload
			FROM notifications WHERE id = $1 AND `+due+` FOR UPDATE SKIP LOCKED`, j.ID).
			Scan(&status, &attempts, &version, &uncertain, &firstAttempt, &j.Email)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		// still "sending" after the lease means we crashed mid-send
		uncertain = uncertain || status == "sending"

		var current bool
		if err := tx.QueryRow(ctx, `SELECT archived_at IS NULL AND is_available AND version = $2
			FROM menu_items WHERE id = $1`, itemID, version).Scan(&current); err != nil {
			return err
		}
		obsolete := subscriptionStatus != "active" || !current
		windowClosed := uncertain && firstAttempt != nil && time.Since(*firstAttempt) > idempotencyWindow
		if obsolete || windowClosed || attempts >= maxAttempts {
			final, reason := "failed", "retries exhausted"
			if obsolete {
				final, reason = "skipped", "no longer relevant"
			}
			if _, err := tx.Exec(ctx, `UPDATE notifications SET status = $2, delivery_uncertain = $3,
				last_error = coalesce(last_error, $4) WHERE id = $1`, j.ID, final, uncertain, reason); err != nil {
				return err
			}
			if uncertain {
				return cancelAsUncertain(ctx, tx, j.SubscriptionID)
			}
			return nil
		}

		j.Attempt = attempts + 1
		_, err = tx.Exec(ctx, `UPDATE notifications SET status = 'sending', attempts = $2, delivery_uncertain = $3,
			first_attempt_at = coalesce(first_attempt_at, now()), next_attempt_at = now() + $4::interval
			WHERE id = $1`, j.ID, j.Attempt, uncertain, claimLease)
		job = &j
		return err
	})
	if err != nil {
		job = nil
	}
	return job, found, err
}

func Record(ctx context.Context, db *pgxpool.Pool, job Job, messageID string, sendErr error) error {
	return pgx.BeginFunc(ctx, db, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SELECT 1 FROM subscriptions WHERE id = $1 FOR UPDATE`, job.SubscriptionID); err != nil {
			return err
		}
		var uncertain bool
		err := tx.QueryRow(ctx, `SELECT delivery_uncertain FROM notifications
			WHERE id = $1 AND status = 'sending' AND attempts = $2 FOR UPDATE`, job.ID, job.Attempt).Scan(&uncertain)
		if errors.Is(err, pgx.ErrNoRows) {
			slog.Warn("ignoring outdated result", "notification", job.ID)
			return nil
		}
		if err != nil {
			return err
		}

		if sendErr == nil {
			if _, err := tx.Exec(ctx, `UPDATE notifications SET status = 'sent', sent_at = now(),
				provider_message_id = $2, last_error = NULL WHERE id = $1`, job.ID, messageID); err != nil {
				return err
			}
			// keeps a cancel made while sending
			_, err := tx.Exec(ctx, `UPDATE subscriptions SET status = 'notified', completed_at = now()
				WHERE id = $1 AND status = 'active'`, job.SubscriptionID)
			return err
		}

		var rejected *RejectedError
		var limited *RateLimitedError
		definite := errors.As(sendErr, &rejected)
		isLimited := errors.As(sendErr, &limited)
		uncertain = uncertain || (!definite && !isLimited)

		if !definite && job.Attempt < maxAttempts {
			delay := retryDelays[job.Attempt-1]
			if isLimited {
				delay = max(delay, limited.RetryAfter)
			}
			_, err := tx.Exec(ctx, `UPDATE notifications SET status = 'pending', last_error = $2,
				delivery_uncertain = $3, next_attempt_at = now() + $4::interval WHERE id = $1`,
				job.ID, sendErr.Error(), uncertain, delay)
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE notifications SET status = 'failed', last_error = $2,
			delivery_uncertain = $3 WHERE id = $1`, job.ID, sendErr.Error(), uncertain); err != nil {
			return err
		}
		if uncertain {
			return cancelAsUncertain(ctx, tx, job.SubscriptionID)
		}
		return nil
	})
}

func ProcessNext(ctx context.Context, db *pgxpool.Pool, sender Sender) (bool, error) {
	job, found, err := ClaimNext(ctx, db)
	if err != nil || job == nil {
		return found, err
	}
	// finish even if we're shutting down
	ctx = context.WithoutCancel(ctx)
	messageID, sendErr := sender.Send(ctx, job.Email, job.Key())
	if sendErr != nil {
		slog.Warn("email attempt failed", "notification", job.ID, "attempt", job.Attempt, "error", sendErr)
	}
	return true, Record(ctx, db, *job, messageID, sendErr)
}
