// receipts.go
// Keeps one receipt per person, action and browser attempt id for new-row saves (#194).
// Bridges the request transaction and public.system_row_submission_receipts.
// Exists so a resent save returns the first result instead of creating the row twice.
//
// The reservation is written in the save's own transaction before any business row
// or final file. A second attempt with the same id waits on the first one's unique
// key: when the first commits it sees the receipt, when the first rolls back it
// reserves the id itself. The receipt never outlives a failed save, so a refused
// save leaves the id usable, and a completed receipt always names its row.
package row_submission_receipts

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"sync/atomic"
	"time"

	"github.com/lib/pq"
)

// ActionAddRow is the generic add-row form save (/api/add-row-multipart).
const ActionAddRow = "add_row"

// Key identifies one attempt. UserID is the verified signed-in person, never a
// value the browser sends, so one person's receipt is never another's result.
type Key struct {
	UserID    int
	Action    string
	AttemptID string
}

// Outcome tells the handler what to do with the save.
type Outcome int

const (
	// Reserved: this is the first attempt. Save, then Complete before answering.
	Reserved Outcome = iota
	// Replayed: the same save already succeeded; answer with RowID and write nothing.
	Replayed
	// Conflict: the id was already used for other content or another dataset.
	Conflict
	// InProgress: the first attempt is still running after the wait limit.
	InProgress
)

// Reservation is the result of Reserve. RowID is set for Replayed.
type Reservation struct {
	Outcome Outcome
	RowID   int64
	key     Key
}

// defaultWaitLimit bounds how long a resend waits for a first attempt that is
// still saving. A lost reply normally arrives after the first save finished.
const defaultWaitLimit = 15 * time.Second

var waitLimit atomic.Int64

func init() { waitLimit.Store(int64(defaultWaitLimit)) }

// SetWaitLimitForTest shortens the wait for a running first attempt and returns
// the function that restores the previous limit.
func SetWaitLimitForTest(limit time.Duration) (restore func()) {
	previous := waitLimit.Swap(int64(limit))
	return func() { waitLimit.Store(previous) }
}

// Reserve claims key for this transaction or reports the earlier attempt's result.
// tableUID and digest bind the receipt to the dataset and the content saved.
func Reserve(ctx context.Context, tx *sql.Tx, key Key, tableUID int64, digest string) (Reservation, error) {
	if tx == nil || key.UserID <= 1 || key.Action == "" || key.AttemptID == "" || tableUID <= 0 || digest == "" {
		return Reservation{}, errors.New("submission receipt: incomplete reservation")
	}
	// The wait for a running first attempt is a lock wait on its unique key; bound
	// only that statement and restore the request's own setting afterwards.
	var previousTimeout string
	if err := tx.QueryRowContext(ctx, `SELECT current_setting('lock_timeout')`).Scan(&previousTimeout); err != nil {
		return Reservation{}, fmt.Errorf("submission receipt: %w", err)
	}
	limit := strconv.FormatInt(time.Duration(waitLimit.Load()).Milliseconds(), 10) + "ms"
	if _, err := tx.ExecContext(ctx, `SELECT set_config('lock_timeout', $1, true)`, limit); err != nil {
		return Reservation{}, fmt.Errorf("submission receipt: %w", err)
	}
	inserted, err := tx.ExecContext(ctx, `INSERT INTO public.system_row_submission_receipts
		(user_id, action, attempt_id, table_uid, content_digest)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (user_id, action, attempt_id) DO NOTHING`,
		key.UserID, key.Action, key.AttemptID, tableUID, digest)
	if err != nil {
		var pqErr *pq.Error
		if errors.As(err, &pqErr) && pqErr.Code == "55P03" {
			// The transaction is aborted; the caller refuses and it rolls back.
			return Reservation{Outcome: InProgress, key: key}, nil
		}
		return Reservation{}, fmt.Errorf("submission receipt: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `SELECT set_config('lock_timeout', $1, true)`, previousTimeout); err != nil {
		return Reservation{}, fmt.Errorf("submission receipt: %w", err)
	}
	if count, err := inserted.RowsAffected(); err != nil {
		return Reservation{}, fmt.Errorf("submission receipt: %w", err)
	} else if count == 1 {
		return Reservation{Outcome: Reserved, key: key}, nil
	}

	// The earlier attempt committed. READ COMMITTED gives this statement a new
	// snapshot, so the receipt it waited for is visible here.
	var storedTableUID int64
	var storedDigest string
	var rowID sql.NullInt64
	if err := tx.QueryRowContext(ctx, `SELECT table_uid, content_digest, row_id
		FROM public.system_row_submission_receipts
		WHERE user_id = $1 AND action = $2 AND attempt_id = $3`,
		key.UserID, key.Action, key.AttemptID).Scan(&storedTableUID, &storedDigest, &rowID); err != nil {
		return Reservation{}, fmt.Errorf("submission receipt: %w", err)
	}
	if storedTableUID != tableUID || storedDigest != digest {
		return Reservation{Outcome: Conflict, key: key}, nil
	}
	if !rowID.Valid {
		return Reservation{}, errors.New("submission receipt: committed receipt has no result")
	}
	return Reservation{Outcome: Replayed, RowID: rowID.Int64, key: key}, nil
}

// Complete records the saved row on a Reserved receipt in the same transaction,
// so the receipt and the row it names commit or roll back together.
func (reservation Reservation) Complete(ctx context.Context, tx *sql.Tx, rowID int64) error {
	if reservation.Outcome != Reserved || rowID <= 0 {
		return errors.New("submission receipt: nothing reserved to complete")
	}
	result, err := tx.ExecContext(ctx, `UPDATE public.system_row_submission_receipts
		SET row_id = $4, completed = now()
		WHERE user_id = $1 AND action = $2 AND attempt_id = $3 AND row_id IS NULL`,
		reservation.key.UserID, reservation.key.Action, reservation.key.AttemptID, rowID)
	if err != nil {
		return fmt.Errorf("submission receipt: %w", err)
	}
	count, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("submission receipt: %w", err)
	}
	if count != 1 {
		return fmt.Errorf("submission receipt: completed %d receipts, want 1", count)
	}
	return nil
}
