// Package curby retrieves public quantum randomness results from CURBy.
package curby

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const quantumResultURL = "https://random.colorado.edu/api/curbyq/round/latest/result"

// Pulse is a successful quantum result published by CURBy.
type Pulse struct {
	Value     [64]byte
	Round     int64
	Timestamp time.Time
}

// Latest fetches the most recent successful quantum result, which may be
// historical. It checks the response format and relies on HTTPS for provenance.
func Latest(ctx context.Context, client *http.Client) (Pulse, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, quantumResultURL, nil)
	if err != nil {
		return Pulse{}, err
	}

	response, err := client.Do(req)
	if err != nil {
		return Pulse{}, fmt.Errorf("fetch CURBy quantum result: %w", err)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return Pulse{}, fmt.Errorf("fetch CURBy quantum result: HTTP %d", response.StatusCode)
	}

	// CURBy encodes the randomness as an unpadded base64 string in DAG-JSON.
	var result struct {
		Data struct {
			Content struct {
				Payload struct {
					Round      int64
					Stage      string
					Timestamp  time.Time
					Randomness struct {
						Link struct {
							Bytes string
						} `json:"/"`
					}
				}
			}
		}
	}

	const maxResultSize = 64 * 1024
	body, err := io.ReadAll(io.LimitReader(response.Body, maxResultSize+1))
	if err != nil {
		return Pulse{}, fmt.Errorf("read CURBy quantum result: %w", err)
	}
	if len(body) > maxResultSize {
		return Pulse{}, fmt.Errorf("CURBy quantum result exceeds %d bytes", maxResultSize)
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return Pulse{}, fmt.Errorf("decode CURBy quantum result: %w", err)
	}

	payload := result.Data.Content.Payload
	value, err := base64.RawStdEncoding.DecodeString(payload.Randomness.Link.Bytes)
	if err != nil || len(value) != len(Pulse{}.Value) || payload.Stage != "randomness" || payload.Round <= 0 || payload.Timestamp.IsZero() {
		return Pulse{}, fmt.Errorf("CURBy returned an invalid quantum result")
	}

	return Pulse{Value: [64]byte(value), Round: payload.Round, Timestamp: payload.Timestamp}, nil
}
