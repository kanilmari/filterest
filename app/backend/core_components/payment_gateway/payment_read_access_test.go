// payment_read_access_test.go
// Refuses ambiguous checkout declarations before a provider order can be created.
package payment_gateway

import (
	"errors"
	"testing"
)

func TestCreatePaymentRefusesInvalidReadAccess(t *testing.T) {
	for _, req := range []PaymentRequest{
		{OwnerUserID: 1}, {OwnerUserID: -3}, {OwnerUserID: 42, GuestReceipt: true},
	} {
		if _, err := CreatePayment(req); !errors.Is(err, errInvalidPaymentAccess) {
			t.Fatalf("invalid read access must be rejected before provider contact, got %v", err)
		}
	}
}
