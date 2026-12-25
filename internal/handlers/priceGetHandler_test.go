package handlers

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestParseSteamPriceToCents(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    int
		wantErr bool
	}{
		{name: "integer TWD", input: "NT$ 70", want: 7000},
		{name: "decimal TWD", input: "NT$ 71.18", want: 7118},
		{name: "float rounding edge case", input: "NT$ 19.99", want: 1999},
		{name: "thousands separator", input: "NT$ 1,234.50", want: 123450},
		{name: "single decimal digit", input: "NT$ 70.5", want: 7050},
		{name: "empty string", input: "", wantErr: true},
		{name: "zero price", input: "NT$ 0", wantErr: true},
		{name: "negative price", input: "NT$ -10", wantErr: true},
		{name: "non-numeric", input: "N/A", wantErr: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseSteamPriceToCents(tc.input)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("parseSteamPriceToCents(%q) = %d, want error", tc.input, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("parseSteamPriceToCents(%q) unexpected error: %v", tc.input, err)
			}
			if got != tc.want {
				t.Fatalf("parseSteamPriceToCents(%q) = %d, want %d", tc.input, got, tc.want)
			}
		})
	}
}

func TestFetchMarketPrice(t *testing.T) {
	tests := []struct {
		name       string
		statusCode int
		body       string
		want       int
		wantErr    bool
	}{
		{
			name:       "uses lowest_price",
			statusCode: http.StatusOK,
			body:       `{"success":true,"lowest_price":"NT$ 70","volume":"68,317","median_price":"NT$ 71.18"}`,
			want:       7000,
		},
		{
			name:       "falls back to median_price when lowest_price missing",
			statusCode: http.StatusOK,
			body:       `{"success":true,"volume":"68,317","median_price":"NT$ 71.18"}`,
			want:       7118,
		},
		{
			name:       "non-200 status returns error",
			statusCode: http.StatusNotFound,
			body:       `<html><body>404 Not Found</body></html>`,
			wantErr:    true,
		},
		{
			name:       "success false returns error",
			statusCode: http.StatusOK,
			body:       `{"success":false}`,
			wantErr:    true,
		},
		{
			name:       "invalid JSON returns error",
			statusCode: http.StatusOK,
			body:       `not json`,
			wantErr:    true,
		},
		{
			name:       "both prices missing returns error",
			statusCode: http.StatusOK,
			body:       `{"success":true,"volume":"100"}`,
			wantErr:    true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tc.statusCode)
				_, _ = w.Write([]byte(tc.body))
			}))
			defer srv.Close()

			got, err := fetchMarketPrice(srv.Client(), srv.URL)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("fetchMarketPrice() = %d, want error", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("fetchMarketPrice() unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("fetchMarketPrice() = %d, want %d", got, tc.want)
			}
		})
	}
}
