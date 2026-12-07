// login_factor_retention_bound_test.go
// Keeps the sign-in factor failure memory inside the daily retention round's 48-hour event cutoff.
// Bridges auth's limiter window and system_table_tools.staleOTPSendEventAge, which cannot import each other.
// Exists so lengthening the limiter window cannot let the round delete failures a limit still counts.
package auth

import (
	"testing"
	"time"
)

func TestLoginFactorRetentionStaysInsideTheDailyEventCutoff(t *testing.T) {
	if loginFactorRetention >= 48*time.Hour {
		t.Fatal("the daily retention round removes otp_send_events after 48 hours; raise staleOTPSendEventAge first", loginFactorRetention)
	}
}
