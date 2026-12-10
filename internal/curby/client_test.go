package curby

import (
	"context"
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestLatest(t *testing.T) {
	var expected [64]byte
	for i := range expected {
		expected[i] = byte(i + 1)
	}

	sample := base64.RawStdEncoding.EncodeToString(expected[:])
	result := func(stage, value string) string {
		return fmt.Sprintf(`{"data":{"content":{"payload":{"round":28297,"stage":%q,"timestamp":"2025-08-22T19:42:38.156Z","randomness":{"/":{"bytes":%q}}}}}}`, stage, value)
	}

	for _, test := range []struct {
		name      string
		status    int
		body      string
		wantError bool
	}{
		{name: "quantum result", status: 200, body: result("randomness", sample)},
		{name: "HTTP failure", status: 503, body: result("randomness", sample), wantError: true},
		{name: "no quantum result", status: 200, body: result("params", sample), wantError: true},
		{name: "invalid encoding", status: 200, body: result("randomness", "!"), wantError: true},
		{name: "short sample", status: 200, body: result("randomness", "AQ"), wantError: true},
		{name: "oversized result", status: 200, body: result("randomness", sample) + strings.Repeat(" ", 65536), wantError: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			client := &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
				if req.URL.String() != quantumResultURL || req.Method != http.MethodGet {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL)
				}
				return &http.Response{StatusCode: test.status, Body: io.NopCloser(strings.NewReader(test.body))}, nil
			})}

			pulse, err := Latest(context.Background(), client)
			if test.wantError {
				if err == nil {
					t.Fatal("expected fetch to fail")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if pulse.Value != expected || pulse.Round != 28297 || pulse.Timestamp.Format(time.RFC3339Nano) != "2025-08-22T19:42:38.156Z" {
				t.Fatalf("unexpected pulse: %+v", pulse)
			}
		})
	}
}
