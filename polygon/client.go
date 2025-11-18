package polygon

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const baseURL = "https://api.polygon.io/v2"

type Client struct {
	apiKey     string
	httpClient *http.Client
}

type PreviousCloseResponse struct {
	Ticker  string `json:"ticker"`
	Results []struct {
		T  interface{} `json:"T"`  // timestamp (can be string or int64)
		O  float64     `json:"o"`  // open
		H  float64     `json:"h"`  // high
		L  float64     `json:"l"`  // low
		C  float64     `json:"c"`  // close
		V  float64     `json:"v"`  // volume
		VW float64     `json:"vw"` // volume weighted
		N  int         `json:"n"`  // number of transactions
	} `json:"results"`
	Status       string `json:"status"`
	RequestID    string `json:"request_id"`
	Count        int    `json:"count"`
	ResultsCount int    `json:"resultsCount"`
}

type StockPrice struct {
	Ticker        string
	CurrentPrice  float64
	PreviousClose float64
	Change        float64
	ChangePercent float64
}

func NewClient(apiKey string) *Client {
	return &Client{
		apiKey: apiKey,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// GetPreviousClose gets the previous day's close price for a stock
func (c *Client) GetPreviousClose(ticker string) (*PreviousCloseResponse, error) {
	url := fmt.Sprintf("%s/aggs/ticker/%s/prev", baseURL, ticker)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("error creating request: %w", err)
	}

	q := req.URL.Query()
	q.Add("apiKey", c.apiKey)
	q.Add("adjusted", "true")
	req.URL.RawQuery = q.Encode()

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("error making request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API returned status %d: %s", resp.StatusCode, string(body))
	}

	var result PreviousCloseResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("error decoding response: %w", err)
	}

	if result.Status != "OK" || len(result.Results) == 0 {
		return nil, fmt.Errorf("no data available for ticker %s", ticker)
	}

	return &result, nil
}

// GetStockPrice gets the current stock price and calculates the change
func (c *Client) GetStockPrice(ticker string) (*StockPrice, error) {
	prevData, err := c.GetPreviousClose(ticker)
	if err != nil {
		return nil, err
	}

	if len(prevData.Results) == 0 {
		return nil, fmt.Errorf("no results for ticker %s", ticker)
	}

	// The previous close endpoint gives us the previous trading day's data
	// We'll show the change from open to close for that day
	// This represents how the stock performed during the last trading day
	openPrice := prevData.Results[0].O
	closePrice := prevData.Results[0].C

	change := closePrice - openPrice
	changePercent := (change / openPrice) * 100

	return &StockPrice{
		Ticker:        ticker,
		CurrentPrice:  closePrice,
		PreviousClose: openPrice,
		Change:        change,
		ChangePercent: changePercent,
	}, nil
}
