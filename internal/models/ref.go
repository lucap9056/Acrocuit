package models

type Ref[T ~string] struct {
	Id T `json:"id"`
}

type SpaceGroupRef struct {
	Ref[SpaceGroupId] `tstype:",extends"`
	SpacesRevision    int `json:"spaces_revision"`
}

type SwitchPanelSpaceRef struct {
	Ref[SpaceId]         `tstype:",extends"`
	SwitchPanelsRevision int `json:"switch_panels_revision"`
}

type DeviceSpaceRef struct {
	Ref[SpaceId]    `tstype:",extends"`
	DevicesRevision int `json:"devices_revision"`
}

type SwitchPanelRef struct {
	Ref[SwitchPanelId] `tstype:",extends"`
	SwitchesRevision   int `json:"switches_revision"`
}
