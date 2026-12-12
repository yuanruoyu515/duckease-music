package spotify

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"
)

// Spotify sending the listener back with someone else's state, as a stale
// tab would, doesn't end the login; their refusal does, with its error.
func TestLoginChecksState(t *testing.T) {
	l, done := testLogin(t, nil)
	if status, _ := loginCallback(t, l, url.Values{"state": {"stale"}, "code": {"x"}}); status != http.StatusBadRequest {
		t.Fatalf("stale callback: HTTP %d", status)
	}
	loginCallback(t, l, url.Values{"state": {l.state}, "error": {"access_denied"}})
	if err := <-done; err == nil || !strings.Contains(err.Error(), "access_denied") {
		t.Errorf("Wait = %v", err)
	}
}

func testLogin(t *testing.T, authorized func()) (*Login, <-chan error) {
	t.Helper()
	l, err := startLogin(strings.Repeat("a", 32), "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	t.Cleanup(cancel)
	done := make(chan error, 1)
	go func() { done <- l.Wait(ctx, authorized) }()
	return l, done
}

func loginCallback(t *testing.T, l *Login, q url.Values) (int, string) {
	t.Helper()
	client := &http.Client{Timeout: 5 * time.Second}
	res, err := client.Get("http://" + l.ln.Addr().String() + "/callback?" + q.Encode())
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	return res.StatusCode, string(body)
}

type roundTrip func(*http.Request) (*http.Response, error)

func (f roundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// The browser can finish while DuckEase cannot reach Spotify; a failed check must leave the old login in place.
func TestLoginChecksAccountAfterBrowserCallback(t *testing.T) {
	for _, blockedHost := range []string{"accounts.spotify.com", "api.spotify.com", ""} {
		name := blockedHost
		if name == "" {
			name = "both reachable"
		}
		t.Run(name, func(t *testing.T) {
			client, old, at, write := httpClient, cur, loadedAt, writeSecret
			defer func() { httpClient, cur, loadedAt, writeSecret = client, old, at, write }()
			cur, loadedAt = &session{User: "old", Refresh: "old-refresh"}, time.Now()
			saved := false
			writeSecret = func([]byte) error { saved = true; return nil }
			networkErr := errors.New("connection timed out")
			httpClient = &http.Client{Transport: roundTrip(func(req *http.Request) (*http.Response, error) {
				if req.URL.Host == blockedHost {
					return nil, networkErr
				}
				body := `{"access_token":"new-access","refresh_token":"new-refresh","expires_in":3600}`
				if req.URL.Host == "api.spotify.com" {
					if got := req.Header.Get("Authorization"); got != "Bearer new-access" {
						t.Errorf("profile used %q", got)
					}
					body = `{"id":"new","display_name":"New"}`
				}
				return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body))}, nil
			})}
			authorized := make(chan struct{})
			l, done := testLogin(t, func() { close(authorized) })
			status, body := loginCallback(t, l, url.Values{"state": {l.state}, "code": {"valid"}})
			if status != http.StatusOK || strings.Contains(body, "已连接 Spotify") {
				t.Errorf("callback claimed the connection was ready: %d %q", status, body)
			}
			err := <-done
			select {
			case <-authorized:
			default:
				t.Error("the app was not told that the browser returned")
			}
			id, _ := Account()
			if blockedHost != "" {
				var request *url.Error
				if !errors.Is(err, networkErr) || !errors.As(err, &request) || !strings.Contains(request.URL, blockedHost) || saved || id != "old" {
					t.Errorf("err = %v, saved = %v, account = %q", err, saved, id)
				}
				return
			}
			if err != nil || !saved || id != "new" || NeedsReconnect() {
				t.Errorf("err = %v, saved = %v, account = %q, needs reconnect = %v", err, saved, id, NeedsReconnect())
			}
		})
	}
}

// A refresh refused because the other process refreshed at the same
// moment, rotating the token, takes what that process kept, instead of
// deleting it and signing both out.
func TestRefreshRaceKeepsTheOthersToken(t *testing.T) {
	keychain := []byte(`{"clientId":"c","refresh":"old","access":"x","expiry":"2000-01-01T00:00:00Z"}`)
	r, w, d, client := readSecret, writeSecret, deleteSecret, httpClient
	defer func() { readSecret, writeSecret, deleteSecret, httpClient, cur = r, w, d, client, nil }()
	readSecret = func() ([]byte, error) { return keychain, nil }
	writeSecret = func(b []byte) error { keychain = b; return nil }
	deleted := false
	deleteSecret = func() { deleted = true }
	cur = nil
	httpClient = &http.Client{Transport: roundTrip(func(req *http.Request) (*http.Response, error) {
		// Meanwhile the other process refreshed and kept a new token.
		keychain = []byte(`{"clientId":"c","refresh":"new","access":"fresh","expiry":"2999-01-01T00:00:00Z"}`)
		return &http.Response{StatusCode: 400, Body: io.NopCloser(strings.NewReader(`{"error":"invalid_grant"}`)), Header: http.Header{}}, nil
	})}
	tok, err := accessToken()
	if err != nil || tok != "fresh" || deleted {
		t.Errorf("token %q, err %v, deleted %v", tok, err, deleted)
	}
}
