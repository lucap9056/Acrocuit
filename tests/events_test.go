package test

import (
	"acrocuit/internal/realtime"
	"bufio"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func testStreamEvents(t *testing.T, c *client, _ *building) {
	spaceGroupPath := newSpaceGroup(t, c)

	req := newRequest(t, http.MethodGet, spaceGroupPath+"/events", nil)
	res := c.open(req)
	defer res.Body.Close()
	require.Equal(t, http.StatusOK, res.StatusCode, "open event stream")
	contentType := res.Header.Get("Content-Type")
	assert.Equal(t, "text/event-stream", contentType)

	rawExpiresAt := res.Header.Get("X-Events-Expires-At")
	expiresAt, err := time.Parse(time.RFC3339, rawExpiresAt)
	require.NoError(t, err, "parse X-Events-Expires-At")
	maxExpiresAt := time.Now().Add(time.Hour)
	assert.WithinDuration(t, maxExpiresAt, expiresAt, time.Minute, "stream expires within its max lifetime")

	spaceId := newSpace(t, c, spaceGroupPath, "space")

	var event realtime.Event
	scanner := bufio.NewScanner(res.Body)
	for scanner.Scan() {
		line := scanner.Text()
		payload, found := strings.CutPrefix(line, "data: ")
		if !found {
			continue
		}
		raw := []byte(payload)
		require.NoError(t, json.Unmarshal(raw, &event), "decode event")
		break
	}
	require.NoError(t, scanner.Err(), "read event stream")

	assert.Equal(t, realtime.SpaceCreated, event.Type)
	assert.Equal(t, spaceId, event.Id)

	missingPath := "/space-groups/01a2352a-0000-7000-8000-000000000000/events"
	req = newRequest(t, http.MethodGet, missingPath, nil)
	assert.Equal(t, http.StatusNotFound, c.Send(req, nil), "stream a missing space group")
}

func testStreamEventsClosesWhenIdentityExpires(t *testing.T, c *client, _ *building) {
	if identitySecret == "" {
		t.Skip("identity tokens are not signed")
	}

	spaceGroupPath := newSpaceGroup(t, c)

	lifetime := 2 * time.Second
	shortLived := c.with(t)
	shortLived.identityToken = signIdentityToken(t, lifetime)

	openedAt := time.Now()
	req := newRequest(t, http.MethodGet, spaceGroupPath+"/events", nil)
	res := shortLived.open(req)
	defer res.Body.Close()
	require.Equal(t, http.StatusOK, res.StatusCode, "open event stream")

	_, err := io.Copy(io.Discard, res.Body)
	require.NoError(t, err, "stream ends without error")

	elapsed := time.Since(openedAt)
	deadline := lifetime + time.Second
	assert.Less(t, elapsed, deadline, "stream closes when the identity expires")
}
