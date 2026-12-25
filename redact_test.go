package rememberthemilk

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

type failingTransport struct{}

func (failingTransport) RoundTrip(*http.Request) (*http.Response, error) {
	return nil, errors.New("connection refused")
}

func TestClient_Do_RedactsCredentialsInErrors(t *testing.T) {
	client := NewClient("my-api-key", "my-secret", "my-token", &http.Client{Transport: failingTransport{}})

	_, _, err := client.Authentication.GetToken(context.Background(), "my-frob")

	var urlError *url.Error
	if !errors.As(err, &urlError) {
		t.Fatalf("GetToken() error = %v, expected a *url.Error", err)
	}
	for _, credential := range []string{"my-api-key", "my-token", "my-frob"} {
		if strings.Contains(err.Error(), credential) {
			t.Errorf("error contains the credential %q: %v", credential, err)
		}
	}

	u, parseErr := url.Parse(urlError.URL)
	if parseErr != nil {
		t.Fatal(parseErr)
	}
	if got := u.Query().Get("api_sig"); got != "REDACTED" {
		t.Errorf("api_sig = %q, expected REDACTED", got)
	}
	if got := u.Query().Get("method"); got != "rtm.auth.getToken" {
		t.Errorf("method = %q, expected it to stay readable", got)
	}
}
