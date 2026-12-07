// verification_code_retention.go
// Removes expired one-time sign-in and confirmation codes in the daily retention round.
// Bridges the round and otp.RemoveExpiredCodes, which works through the confidential pool
// that alone may touch the restricted code table.
// Exists because a code is usable for five minutes but its row, with the address the code was
// sent to, otherwise stayed for good: only verifying or replacing the same code removed it.
package system_table_tools

import (
	"context"
	"log"
	"time"

	backend "easelect/backend/core_components"
	"easelect/backend/core_components/otp"
	"easelect/backend/core_components/runtime_grants"
)

// expiredVerificationCodeGrace keeps a code for an hour after it expires. A code
// created with deferred delivery (otp.CreateOTPWithDelivery) has no expiry until
// its e-mail has gone, so its creation time must also be an hour old before it
// goes. The round runs daily, so a code goes at most about a day after it expired.
const expiredVerificationCodeGrace = time.Hour

// staleOTPSendEventAge outlasts every limiter window kept in
// restricted.otp_send_events: the longest is the sign-in factor failure memory,
// 24 hours plus the longest wait (auth.loginFactorRetention, 25 hours). An
// event older than this no longer counts towards any limit.
const staleOTPSendEventAge = 48 * time.Hour

// removeExpiredVerificationCodes and removeStaleOTPSendEvents are the
// confidential-pool deletes; tests replace them.
var removeExpiredVerificationCodes = otp.RemoveExpiredCodes
var removeStaleOTPSendEvents = otp.RemoveStaleSendEvents

// runExpiredVerificationCodeRetention logs counts only, never addresses or accounts.
func runExpiredVerificationCodeRetention(ctx context.Context, now time.Time) {
	if backend.DbConfidential == nil {
		return
	}
	codeCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	var removed, events int64
	err := runtime_grants.WithRequestBarrier(codeCtx, backend.DbLifecycle, func(ctx context.Context) error {
		var err error
		if removed, err = removeExpiredVerificationCodes(ctx, now.Add(-expiredVerificationCodeGrace)); err != nil {
			return err
		}
		events, err = removeStaleOTPSendEvents(ctx, now.Add(-staleOTPSendEventAge))
		return err
	})
	if err != nil {
		log.Printf("[data-retention] removing expired one-time codes failed: %v", err)
	}
	if removed > 0 || events > 0 {
		log.Printf("[data-retention] removed %d expired one-time code(s) and %d old code-send or failed-attempt event(s)", removed, events)
	}
}
