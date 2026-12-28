package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"regexp"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestState starts the server with the state of a previous run, and reads the
// state that the next run gets.
func TestState(t *testing.T) {
	// The limits are full again at these times, so the server keeps them.
	clip := time.Now().Add(7 * time.Minute).UTC().Truncate(time.Second)
	pictures := time.Now().Add(3 * time.Minute).UTC().Truncate(time.Second)

	tcs := map[string]struct {
		state    string
		clip     time.Time
		pictures time.Time
		warns    bool
	}{
		"first run": {clip: time.Now(), pictures: time.Now()},
		"previous run": {
			state: fmt.Sprintf(`{"clip":%q,"pictures":%q}`, clip.Format(time.RFC3339), pictures.Format(time.RFC3339)),
			clip:  clip, pictures: pictures,
		},
		"bad state": {state: "secret", clip: time.Now(), pictures: time.Now(), warns: true},
	}
	for name, tc := range tcs {
		t.Run(name, func(t *testing.T) {
			t.Setenv("TUI_TEST_STATE", tc.state)

			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()

			logs := &buffer{}
			done := make(chan error, 1)

			go func() {
				done <- run(ctx, []string{
					"-addr", "127.0.0.1:0", "-key", filepath.Join(t.TempDir(), "host"),
					"-state-addr", "127.0.0.1:0", "-state-env", "TUI_TEST_STATE",
				}, logs)
			}()

			address := regexp.MustCompile(`"state server started" address=(\S+)`)
			require.Eventually(t, func() bool { return address.MatchString(logs.String()) }, wait, 5*time.Millisecond)

			url := "http://" + address.FindStringSubmatch(logs.String())[1]
			req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, http.NoBody)
			require.NoError(t, err)

			res, err := http.DefaultClient.Do(req)
			require.NoError(t, err)

			body, err := io.ReadAll(res.Body)
			require.NoError(t, err)
			require.NoError(t, res.Body.Close())

			var got struct {
				Clip     time.Time `json:"clip"`
				Pictures time.Time `json:"pictures"`
			}

			require.NoError(t, json.Unmarshal(body, &got))
			assert.WithinDuration(t, tc.clip, got.Clip, wait)
			assert.WithinDuration(t, tc.pictures, got.Pictures, wait)

			if tc.warns {
				assert.Contains(t, logs.String(), "state ignored")
			} else {
				assert.NotContains(t, logs.String(), "state ignored")
			}

			cancel()
			require.NoError(t, <-done)

			_, err = http.DefaultClient.Do(req.Clone(t.Context())) //nolint:bodyclose // It fails.
			require.Error(t, err, "the state server stops with the app")
		})
	}
}
