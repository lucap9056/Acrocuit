package test

import (
	"acrocuit/internal/models"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func testUpdateRejectsStaleAttributesVersion(t *testing.T, c *client, _ *building) {
	spaceId := newSpace(t, c, newSpaceGroup(t, c), "space")
	switchPanelId := newSwitchPanel(t, c, spaceId, "panel")
	upstreamId := newSwitch(t, c, switchPanelId, "upstream")
	switchId := newSwitch(t, c, switchPanelId, "switch")

	var device models.Device
	req := newRequest(t, http.MethodPost, "/spaces/"+spaceId+"/devices", map[string]any{"name": "device"})
	require.Equal(t, http.StatusOK, c.Send(req, &device), "create device")
	if device.AttributesVersion == 0 {
		t.Skip("backend does not track attributes_version")
	}
	devicePath := "/devices/" + string(device.Id)

	req = newRequest(t, http.MethodPost, "/switches/"+switchId+"/upstreams", map[string]any{"upstream_switch_id": upstreamId})
	require.Equal(t, http.StatusOK, c.Send(req, nil), "link upstream")
	req = newRequest(t, http.MethodPost, devicePath+"/switches", map[string]any{"switch_id": switchId})
	require.Equal(t, http.StatusOK, c.Send(req, nil), "attach device")

	missingId := "01a2352a-0000-7000-8000-000000000000"
	for _, tc := range []struct{ name, path, missingPath string }{
		{"SwitchPanel", "/switch-panels/" + switchPanelId, "/switch-panels/" + missingId},
		{"Switch", "/switches/" + switchId, "/switches/" + missingId},
		{"Device", devicePath, "/devices/" + missingId},
		{"SwitchUpstream", "/switches/" + switchId + "/upstreams/" + upstreamId, "/switches/" + switchId + "/upstreams/" + missingId},
		{"DeviceSwitch", devicePath + "/switches/" + switchId, devicePath + "/switches/" + missingId},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := c.with(t)
			body := map[string]any{"attributes": map[string]any{"rating": 16}, "attributes_version": 1}

			var updated struct {
				AttributesVersion int `json:"attributes_version"`
			}
			req := newRequest(t, http.MethodPut, tc.path, body)
			require.Equal(t, http.StatusOK, c.Send(req, &updated), "update with the current version")
			assert.Equal(t, 2, updated.AttributesVersion, "attributes_version is bumped")

			req = newRequest(t, http.MethodPut, tc.path, body)
			assert.Equal(t, http.StatusConflict, c.Send(req, nil), "update with a stale version")

			req = newRequest(t, http.MethodPut, tc.missingPath, body)
			assert.Equal(t, http.StatusNotFound, c.Send(req, nil), "update a missing target")

			req = newRequest(t, http.MethodPut, tc.path, map[string]any{"attributes": map[string]any{"rating": 32}})
			assert.Equal(t, http.StatusBadRequest, c.Send(req, nil), "update attributes without a version")
		})
	}
}
