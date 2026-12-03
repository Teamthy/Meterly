package pgstore_test

import "testing"

func TestREQ017_DatabaseRejectsUnbalancedAndEditedLedger(t *testing.T) {
	TestDatabaseRejectsUnbalancedAndEditedLedger(t)
}
