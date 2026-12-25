package rememberthemilk

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func TestClient_Do_HTTPErrorStatus(t *testing.T) {
	tests := []struct {
		name       string
		statusCode int
		body       string
		wantCode   int
	}{
		{name: "empty body", statusCode: http.StatusInternalServerError, body: "", wantCode: 500},
		{name: "JSON body without an API error", statusCode: http.StatusInternalServerError, body: "{}", wantCode: 500},
		{name: "HTML body", statusCode: http.StatusBadGateway, body: "<html>Bad Gateway</html>", wantCode: 502},
		{name: "API error in the body wins", statusCode: http.StatusBadRequest, body: `{"rsp":{"stat":"fail","err":{"code":"98","msg":"Login failed"}}}`, wantCode: 98},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tt.statusCode)
				_, _ = w.Write([]byte(tt.body))
			}))
			defer server.Close()

			client := NewClient("key", "secret", "token", nil)
			client.BaseURL, _ = url.Parse(server.URL + "/")

			_, _, err := client.Lists.GetList(context.Background())

			var errorResponse *ErrorResponse
			if !errors.As(err, &errorResponse) {
				t.Fatalf("GetList() error = %v, expected an *ErrorResponse", err)
			}
			if errorResponse.Code != tt.wantCode {
				t.Errorf("ErrorResponse.Code = %d, expected %d", errorResponse.Code, tt.wantCode)
			}
		})
	}
}
