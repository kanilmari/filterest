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

// removeExpiredVerificationCodes is the confidential-pool delete; tests replace it.
var removeExpiredVerificationCodes = otp.RemoveExpiredCodes

// runExpiredVerificationCodeRetention logs a count only, never addresses.
func runExpiredVerificationCodeRetention(ctx context.Context, now time.Time) {
	if backend.DbConfidential == nil {
		return
	}
	codeCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	var removed int64
	err := runtime_grants.WithRequestBarrier(codeCtx, backend.DbLifecycle, func(ctx context.Context) error {
		var err error
		removed, err = removeExpiredVerificationCodes(ctx, now.Add(-expiredVerificationCodeGrace))
		return err
	})
	if err != nil {
		log.Printf("[data-retention] removing expired one-time codes failed: %v", err)
		return
	}
	if removed > 0 {
		log.Printf("[data-retention] removed %d expired one-time code(s)", removed)
	}
}
