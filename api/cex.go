package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
)

const apiUrl = "https://cex.io/api/ticker/%s/USD"

func GetCryptoExchangeRates(currency string) (*CurrencyRates, error) {
	if len(currency) != 3 {
		fmt.Println("Currency must be 3 characters long")
		return nil, fmt.Errorf("currency must be 3 characters long")
	}
	upCurrency := strings.ToUpper(currency)
	res, err := http.Get(fmt.Sprintf(apiUrl, upCurrency))
	if err != nil {
		return nil, err
	}
	cryptoRate := &CEXResponse{}
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to fetch exchange rate: %s", res.Status)
	} else {
		dataBytes, err := io.ReadAll(res.Body)
		if err != nil {
			return nil, err
		}
		fmt.Printf("Response data: %s\n", string(dataBytes))
		err = json.Unmarshal(dataBytes, cryptoRate)
		if err != nil {
			return nil, err
		}
	}
	return &CurrencyRates{
		Currency: currency,
		Price:    cryptoRate.Last,
	}, nil

	// defer res.Body.Close()
	// return &CurrencyRates{
	// 	Currency: currency,
	// 	Price:    0,
	// }, nil
}

func GetCurrencyData(currency string) {

	rate, err := GetCryptoExchangeRates(currency)
	if err != nil {
		fmt.Printf("Error fetching exchange rate: %v\n", err)
	} else {
		fmt.Printf("Exchange rate for %s: %v, error: %v\n", currency, rate, err)
	}
}

func ApiResponse() {
	currencies := []string{"BTC", "ETH", "LTC"}
	var wg sync.WaitGroup
	for _, currency := range currencies {
		wg.Add(1)
		go func(curr string) {
			GetCurrencyData(curr)
			defer wg.Done()
		}(currency)
	}
	wg.Wait()
}
