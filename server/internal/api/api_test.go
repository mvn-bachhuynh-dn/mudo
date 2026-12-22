package api

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"mudo/internal/model"
	"mudo/internal/store"
)

var t0 = time.Date(2026, 10, 14, 9, 0, 0, 0, time.UTC)

func setup(t *testing.T) (*store.Store, *httptest.Server) {
	t.Helper()
	st := store.New(store.Options{Host: "devbox", Now: func() time.Time { return t0 }})
	srv := httptest.NewServer(Client(st, ClientOptions{
		Token: "secret", Host: "devbox", Version: "test", Started: t0,
		Now:       func() time.Time { return t0.Add(90 * time.Second) },
		PingEvery: 50 * time.Millisecond, SubBuffer: 8,
	}))
	t.Cleanup(srv.Close)
	return st, srv
}

func request(t *testing.T, ctx context.Context, method, url, token string) *http.Response {
	t.Helper()
	req, err := http.NewRequestWithContext(ctx, method, url, nil)
	if err != nil {
		t.Fatal(err)
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	return resp
}

func readEvent(t *testing.T, r *bufio.Reader) (string, []byte) {
	t.Helper()
	var name string
	var data []byte
	for {
		line, err := r.ReadString('\n')
		if err != nil {
			t.Fatalf("read stream: %v", err)
		}
		line = strings.TrimRight(line, "\n")
		switch {
		case line == "" && name != "":
			return name, data
		case strings.HasPrefix(line, "event: "):
			name = strings.TrimPrefix(line, "event: ")
		case strings.HasPrefix(line, "data: "):
			data = []byte(strings.TrimPrefix(line, "data: "))
		}
	}
}

func prompt(id string) model.Event {
	return model.Event{Agent: "claude", SessionID: id, Cwd: "/w/api", Kind: model.EvPrompt, Prompt: "hi"}
}

func TestRejectsBadToken(t *testing.T) {
	_, srv := setup(t)
	for _, token := range []string{"", "wrong"} {
		resp := request(t, context.Background(), "GET", srv.URL+"/v1/health", token)
		resp.Body.Close()
		if resp.StatusCode != http.StatusUnauthorized {
			t.Errorf("token %q: status %d", token, resp.StatusCode)
		}
	}
}

func TestHealth(t *testing.T) {
	_, srv := setup(t)
	resp := request(t, context.Background(), "GET", srv.URL+"/v1/health", "secret")
	defer resp.Body.Close()
	var got struct {
		Version string `json:"version"`
		Uptime  int    `json:"uptime_s"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 200 || got.Version != "test" || got.Uptime != 90 {
		t.Fatalf("status %d, body %+v", resp.StatusCode, got)
	}
}

func TestAck(t *testing.T) {
	st, srv := setup(t)
	st.Apply(prompt("s1"))
	ack := func(id string) int {
		resp := request(t, context.Background(), "POST", srv.URL+"/v1/sessions/"+id+"/ack", "secret")
		resp.Body.Close()
		return resp.StatusCode
	}
	if code := ack("nope"); code != http.StatusNotFound {
		t.Errorf("unknown: %d", code)
	}
	if code := ack("s1"); code != http.StatusConflict {
		t.Errorf("running: %d", code)
	}
	st.Apply(model.Event{Agent: "claude", SessionID: "s1", Kind: model.EvStop})
	if code := ack("s1"); code != http.StatusNoContent {
		t.Errorf("done: %d", code)
	}
}

func TestStream(t *testing.T) {
	st, srv := setup(t)
	st.Apply(prompt("existing"))
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	resp := request(t, ctx, "GET", srv.URL+"/v1/stream", "secret")
	defer resp.Body.Close()
	if ct := resp.Header.Get("Content-Type"); ct != "text/event-stream" {
		t.Fatalf("content type %q", ct)
	}
	r := bufio.NewReader(resp.Body)

	name, data := readEvent(t, r)
	var snap struct {
		ServerNow time.Time       `json:"server_now"`
		Host      string          `json:"host"`
		Sessions  []model.Session `json:"sessions"`
	}
	if err := json.Unmarshal(data, &snap); err != nil || name != "snapshot" {
		t.Fatalf("first event %s %s (%v)", name, data, err)
	}
	if snap.Host != "devbox" || len(snap.Sessions) != 1 || !snap.ServerNow.Equal(t0.Add(90*time.Second)) {
		t.Fatalf("snapshot %+v", snap)
	}

	st.Apply(prompt("new"))
	for {
		name, data = readEvent(t, r)
		if name != "ping" {
			break
		}
	}
	var up struct {
		ServerNow time.Time     `json:"server_now"`
		Session   model.Session `json:"session"`
	}
	if err := json.Unmarshal(data, &up); err != nil || name != "upsert" {
		t.Fatalf("event %s %s (%v)", name, data, err)
	}
	if up.Session.ID != "new" || up.Session.State != model.StateRunning || up.ServerNow.IsZero() {
		t.Fatalf("upsert %+v", up)
	}
}

func TestStreamPings(t *testing.T) {
	_, srv := setup(t)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	resp := request(t, ctx, "GET", srv.URL+"/v1/stream", "secret")
	defer resp.Body.Close()
	r := bufio.NewReader(resp.Body)
	readEvent(t, r)
	if name, data := readEvent(t, r); name != "ping" || !strings.Contains(string(data), "server_now") {
		t.Fatalf("got %s %s", name, data)
	}
}

func TestIngest(t *testing.T) {
	st := store.New(store.Options{Host: "devbox"})
	srv := httptest.NewServer(Ingest(st, "127.0.0.1:7878"))
	defer srv.Close()
	post := func(body string) int {
		req, err := http.NewRequest("POST", srv.URL+"/event", strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Content-Type", "application/json")
		req.Host = "127.0.0.1:7878"
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		return resp.StatusCode
	}
	if code := post(`{"agent":"claude","session_id":"s1","event":"prompt","cwd":"/w"}`); code != http.StatusNoContent {
		t.Fatalf("valid event: %d", code)
	}
	if n := len(st.Snapshot()); n != 1 {
		t.Fatalf("%d sessions", n)
	}
	if code := post(`nope`); code != http.StatusBadRequest {
		t.Errorf("bad json: %d", code)
	}
	if code := post(`{"agent":"claude","event":"prompt"}`); code != http.StatusBadRequest {
		t.Errorf("missing session: %d", code)
	}
	req, _ := http.NewRequest("GET", srv.URL+"/event", nil)
	req.Header.Set("Content-Type", "application/json")
	req.Host = "127.0.0.1:7878"
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusMethodNotAllowed {
		t.Errorf("GET: %d", resp.StatusCode)
	}
}

func TestIngestRejectsBrowserRequests(t *testing.T) {
	st := store.New(store.Options{Host: "devbox"})
	srv := httptest.NewServer(Ingest(st, "127.0.0.1:7878"))
	defer srv.Close()
	const event = `{"agent":"claude","session_id":"s1","event":"prompt","cwd":"/w"}`
	post := func(host, contentType, origin string) int {
		t.Helper()
		req, err := http.NewRequest("POST", srv.URL+"/event", strings.NewReader(event))
		if err != nil {
			t.Fatal(err)
		}
		req.Host = host
		if contentType != "" {
			req.Header.Set("Content-Type", contentType)
		}
		if origin != "" {
			req.Header.Set("Origin", origin)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		return resp.StatusCode
	}
	for _, c := range []struct {
		name, host, contentType, origin string
		want                            int
	}{
		{"origin", "127.0.0.1:7878", "application/json", "https://evil.example", http.StatusForbidden},
		{"text/plain", "127.0.0.1:7878", "text/plain", "", http.StatusForbidden},
		{"no content type", "127.0.0.1:7878", "", "", http.StatusForbidden},
		{"rebound host", "evil.example:7878", "application/json", "", http.StatusForbidden},
		{"other port", "127.0.0.1:9999", "application/json", "", http.StatusForbidden},
		{"hook", "127.0.0.1:7878", "application/json", "", http.StatusNoContent},
		{"json with charset", "127.0.0.1:7878", "application/json; charset=utf-8", "", http.StatusNoContent},
		{"localhost", "localhost:7878", "application/json", "", http.StatusNoContent},
	} {
		if got := post(c.host, c.contentType, c.origin); got != c.want {
			t.Errorf("%s: %d, want %d", c.name, got, c.want)
		}
	}
	if n := len(st.Snapshot()); n != 1 {
		t.Fatalf("%d sessions, want 1", n)
	}
}

func cswapServer(t *testing.T, run CswapRunner) *httptest.Server {
	t.Helper()
	st := store.New(store.Options{Host: "devbox", Now: func() time.Time { return t0 }})
	srv := httptest.NewServer(Client(st, ClientOptions{
		Token: "secret", Host: "devbox", Version: "test", Started: t0, Now: func() time.Time { return t0 },
		PingEvery: time.Second, SubBuffer: 8, Cswap: run,
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestCswapAbsentIs404(t *testing.T) {
	srv := cswapServer(t, nil)
	resp := request(t, context.Background(), "GET", srv.URL+"/v1/cswap", "secret")
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("status %d, want 404", resp.StatusCode)
	}
}

func TestCswapRequiresToken(t *testing.T) {
	srv := cswapServer(t, func(context.Context, ...string) ([]byte, error) { return []byte("{}"), nil })
	resp := request(t, context.Background(), "GET", srv.URL+"/v1/cswap", "")
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("status %d, want 401", resp.StatusCode)
	}
}

func TestCswapListAndSwitch(t *testing.T) {
	var calls [][]string
	srv := cswapServer(t, func(_ context.Context, args ...string) ([]byte, error) {
		calls = append(calls, args)
		return []byte(`{"schemaVersion":1,"accounts":[]}`), nil
	})
	resp := request(t, context.Background(), "GET", srv.URL+"/v1/cswap", "secret")
	body := new(strings.Builder)
	_, _ = bufio.NewReader(resp.Body).WriteTo(body)
	resp.Body.Close()
	if resp.StatusCode != 200 || !strings.Contains(body.String(), "schemaVersion") {
		t.Fatalf("list: %d %q", resp.StatusCode, body.String())
	}
	resp = request(t, context.Background(), "POST", srv.URL+"/v1/cswap/switch/4", "secret")
	resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("switch status %d", resp.StatusCode)
	}
	if len(calls) != 2 || strings.Join(calls[0], " ") != "list --json" || strings.Join(calls[1], " ") != "switch 4" {
		t.Fatalf("calls %v", calls)
	}
}

func TestCswapSwitchRejectsNonNumbers(t *testing.T) {
	ran := false
	srv := cswapServer(t, func(context.Context, ...string) ([]byte, error) { ran = true; return nil, nil })
	for _, n := range []string{"abc", "1;rm", "1234", "-1", "a@b.c"} {
		resp := request(t, context.Background(), "POST", srv.URL+"/v1/cswap/switch/"+n, "secret")
		resp.Body.Close()
		if resp.StatusCode != http.StatusBadRequest && resp.StatusCode != http.StatusNotFound {
			t.Fatalf("%q: status %d", n, resp.StatusCode)
		}
	}
	if ran {
		t.Fatal("runner called for a bad number")
	}
}

func TestCswapFailureIs502(t *testing.T) {
	srv := cswapServer(t, func(context.Context, ...string) ([]byte, error) { return nil, errors.New("no such account") })
	resp := request(t, context.Background(), "POST", srv.URL+"/v1/cswap/switch/9", "secret")
	resp.Body.Close()
	if resp.StatusCode != http.StatusBadGateway {
		t.Fatalf("status %d, want 502", resp.StatusCode)
	}
}

func kiro(id, channel string) model.Event {
	ev := prompt(id)
	ev.Terminal = &model.Terminal{KiroCrew: true, SlackChannel: channel}
	return ev
}

// streamIDs returns the IDs in the snapshot of /v1/stream+query, then the IDs
// upserted by the events applied after it, up to the "last" sentinel.
func streamIDs(t *testing.T, query string) (snapshot, upserts []string) {
	t.Helper()
	st, srv := setup(t)
	st.Apply(prompt("plain"))
	st.Apply(kiro("dash", ""))
	st.Apply(kiro("slack", "C0123456789"))
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	resp := request(t, ctx, "GET", srv.URL+"/v1/stream"+query, "secret")
	defer resp.Body.Close()
	r := bufio.NewReader(resp.Body)

	name, data := readEvent(t, r)
	var snap snapshotMsg
	if err := json.Unmarshal(data, &snap); err != nil || name != "snapshot" {
		t.Fatalf("first event %s %s (%v)", name, data, err)
	}
	for _, s := range snap.Sessions {
		snapshot = append(snapshot, s.ID)
	}

	st.Apply(kiro("dash2", ""))
	st.Apply(kiro("slack2", "C0123456789"))
	st.Apply(prompt("last"))
	for {
		name, data = readEvent(t, r)
		if name != "upsert" {
			continue
		}
		var up upsertMsg
		if err := json.Unmarshal(data, &up); err != nil {
			t.Fatal(err)
		}
		upserts = append(upserts, up.Session.ID)
		if up.Session.ID == "last" {
			return snapshot, upserts
		}
	}
}

func TestStreamKiroCrewFilter(t *testing.T) {
	for _, c := range []struct{ query, snapshot, upserts string }{
		{"", "plain slack", "slack2 last"},
		{"?show_kirocrew=0", "plain slack", "slack2 last"},
		{"?show_kirocrew=1", "dash plain slack", "dash2 slack2 last"},
		{"?show_kirocrew=true", "dash plain slack", "dash2 slack2 last"},
	} {
		snapshot, upserts := streamIDs(t, c.query)
		if got := strings.Join(snapshot, " "); got != c.snapshot {
			t.Errorf("%q snapshot = %q, want %q", c.query, got, c.snapshot)
		}
		if got := strings.Join(upserts, " "); got != c.upserts {
			t.Errorf("%q upserts = %q, want %q", c.query, got, c.upserts)
		}
	}
}
