package api_test

import (
	"testing"

	"aef.org/go-dev/api"
)

func TestApiResponse(t *testing.T) {
	_, err := api.GetCryptoExchangeRates("")
	if err == nil {
		t.Errorf("Expected error for empty currency, got: %v", err)
	}
}
