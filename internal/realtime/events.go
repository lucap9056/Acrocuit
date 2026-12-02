package realtime

type EventType string

type Event struct {
	Type EventType `json:"type"`
	Id   string    `json:"id"`
	Data any       `json:"data,omitempty"`
}

const (
	SpaceGroupUpdated EventType = "space_group.updated"
	SpaceGroupDeleted EventType = "space_group.deleted"

	SpaceCreated EventType = "space.created"
	SpaceUpdated EventType = "space.updated"
	SpaceMoved   EventType = "space.moved"
	SpaceDeleted EventType = "space.deleted"

	SwitchPanelCreated EventType = "switch_panel.created"
	SwitchPanelUpdated EventType = "switch_panel.updated"
	SwitchPanelDeleted EventType = "switch_panel.deleted"

	SwitchCreated EventType = "switch.created"
	SwitchUpdated EventType = "switch.updated"
	SwitchMoved   EventType = "switch.moved"
	SwitchDeleted EventType = "switch.deleted"

	SwitchUpstreamCreated EventType = "switch_upstream.created"
	SwitchUpstreamUpdated EventType = "switch_upstream.updated"
	SwitchUpstreamDeleted EventType = "switch_upstream.deleted"

	DeviceCreated EventType = "device.created"
	DeviceUpdated EventType = "device.updated"
	DeviceDeleted EventType = "device.deleted"

	DeviceSwitchCreated EventType = "device_switch.created"
	DeviceSwitchUpdated EventType = "device_switch.updated"
	DeviceSwitchDeleted EventType = "device_switch.deleted"
)
