package rememberthemilk

import "testing"

func TestClient_NewRequest_UserAgent(t *testing.T) {
	client := NewClient("key", "secret", "", nil)

	req, err := client.NewRequest("GET", "", nil)
	if err != nil {
		t.Fatal(err)
	}
	if got := req.Header.Get("User-Agent"); got != defaultUserAgent {
		t.Errorf("default User-Agent = %q, expected %q", got, defaultUserAgent)
	}

	client.UserAgent = "my-app/1.0"
	req, err = client.NewRequest("GET", "", nil)
	if err != nil {
		t.Fatal(err)
	}
	if got := req.Header.Get("User-Agent"); got != "my-app/1.0" {
		t.Errorf("custom User-Agent = %q, expected my-app/1.0", got)
	}
}
