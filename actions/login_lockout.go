package actions

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/str"
)

const (
	MaxLoginAttempts     = 6
	LoginLockoutDuration = time.Hour
)

type LoginLockoutState struct {
	Attempts  int
	Remaining time.Duration
}

type loginAttemptRow struct {
	AttemptKey    string     `db:"attempt_key"`
	Attempts      int64      `db:"attempts"`
	LockedUntil   *time.Time `db:"locked_until"`
	LastAttemptAt time.Time  `db:"last_attempt_at"`
}

func LoginAttemptKey(email, ipNetwork string) string {
	normalized := strings.ToLower(str.ASCII(strings.TrimSpace(email))) + "|" + strings.TrimSpace(ipNetwork)
	sum := sha256.Sum256([]byte(normalized))

	return hex.EncodeToString(sum[:])
}

func LockoutMinutes(remaining time.Duration) int {
	maxMinutes := int(LoginLockoutDuration / time.Minute)
	minutes := int(math.Ceil(remaining.Minutes()))

	return min(max(minutes, 1), maxMinutes)
}

func CheckLoginLockout(ctx context.Context, key string) (time.Duration, error) {
	row, err := db.Table("login_attempts").
		WhereEq("attempt_key", key).
		First[loginAttemptRow](ctx)
	if _, missing := errors.AsType[*db.NotFoundError](err); missing {
		return 0, nil
	}
	if err != nil {
		return 0, fmt.Errorf("check login lockout: %w", err)
	}

	now := date.Now(ctx)
	if row.LockedUntil == nil {
		return 0, nil
	}
	if row.LockedUntil.After(now) {
		return row.LockedUntil.Sub(now), nil
	}

	if _, err := db.Table("login_attempts").WhereEq("attempt_key", key).Delete(ctx); err != nil {
		return 0, fmt.Errorf("reset expired login lockout: %w", err)
	}

	return 0, nil
}

func RecordFailedLoginAttempt(ctx context.Context, key string) (LoginLockoutState, error) {
	return db.TransactionValueWithAttempts(ctx, 3, func(ctx context.Context) (LoginLockoutState, error) {
		now := date.Now(ctx)
		if _, err := db.Table("login_attempts").InsertOrIgnore(ctx, db.Values{
			"attempt_key":     key,
			"attempts":        0,
			"locked_until":    nil,
			"last_attempt_at": now,
		}); err != nil {
			return LoginLockoutState{}, fmt.Errorf("initialize login attempt row: %w", err)
		}

		row, err := db.Table("login_attempts").
			WhereEq("attempt_key", key).
			LockForUpdate().
			First[loginAttemptRow](ctx)
		if err != nil {
			return LoginLockoutState{}, fmt.Errorf("lock login attempt row: %w", err)
		}

		if row.LockedUntil != nil && row.LockedUntil.After(now) {
			return LoginLockoutState{
				Attempts:  int(row.Attempts),
				Remaining: row.LockedUntil.Sub(now),
			}, nil
		}

		attempts := int(row.Attempts)
		if row.LockedUntil != nil {
			attempts = 0
		}
		attempts++

		var lockedUntil *time.Time
		var remaining time.Duration
		if attempts >= MaxLoginAttempts {
			until := now.Add(LoginLockoutDuration)
			lockedUntil = &until
			remaining = LoginLockoutDuration
		}

		if _, err := db.Table("login_attempts").
			WhereEq("attempt_key", key).
			Update(ctx, db.Values{
				"attempts":        attempts,
				"locked_until":    lockedUntil,
				"last_attempt_at": now,
			}); err != nil {
			return LoginLockoutState{}, fmt.Errorf("update login attempt row: %w", err)
		}

		return LoginLockoutState{
			Attempts:  attempts,
			Remaining: remaining,
		}, nil
	})
}

func ClearLoginAttempts(ctx context.Context, key string) error {
	if _, err := db.Table("login_attempts").WhereEq("attempt_key", key).Delete(ctx); err != nil {
		return fmt.Errorf("clear login attempts: %w", err)
	}

	return nil
}
