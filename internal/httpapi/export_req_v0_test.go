package httpapi_test

import "testing"

func TestREQ050_DataExportIsolation(t *testing.T) {
	TestDataExportIsolationSingleUseAndExpiry(t)
}
