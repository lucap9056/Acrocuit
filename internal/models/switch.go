package models

import (
	"acrocuit/internal/models/columns"
	"acrocuit/schema"
	"fmt"
	"strings"
)

var switchAllFields = []uint8{0, 1, 2, 3, 4, 5}

type Switch struct {
	Id                SwitchId      `json:"id"`
	Name              string        `json:"name"`
	DisplayOrder      int           `json:"display_order"`
	Attributes        Attributes    `json:"attributes" tstype:"Attributes | null"`
	AttributesVersion int           `json:"attributes_version"`
	SwitchPanelId     SwitchPanelId `json:"-"`
	SpaceGroupId      SpaceGroupId  `json:"-"`
	SwitchesRevision  int           `json:"-"`

	SwitchPanel *SwitchPanelRef `json:"switch_panel"`
}

func (s *Switch) Build() {
	if s.SwitchPanel == nil && s.SwitchPanelId != "" {
		s.SwitchPanel = &SwitchPanelRef{Ref: Ref[SwitchPanelId]{Id: s.SwitchPanelId}, SwitchesRevision: s.SwitchesRevision}
	}
}

func (s *Switch) AllValues() []any {
	return s.Values(switchAllFields)
}

type ChainSwitch struct {
	Switch      `tstype:",extends"`
	SwitchPanel *SwitchPanel `json:"switch_panel" tstype:",required"`
}

func (s *ChainSwitch) Build() {
	s.SwitchPanel.Build()
}

func (s *ChainSwitch) ValuesWithPanel() []any {
	s.SwitchPanel = &SwitchPanel{}
	return append(s.AllValues(), s.SwitchPanel.ValuesWithPosition()...)
}

func ParseSwitchColumns(columnsStr string) (string, []uint8, error) {
	if strings.TrimSpace(columnsStr) == "" {
		return SWITCH_ALL_COLUMNS, switchAllFields, nil
	}

	collector := columns.NewCollector(columnsStr)
	defer collector.Release()

	scanner := columns.NewScanner(columnsStr)

	for scanner.Next() {
		col := scanner.Text()
		switch col {
		case schema.Switches_ID, schema.FullSwitches_ID:
			collector.Append(0, schema.FullSwitches_ID)
		case schema.Switches_NAME, schema.FullSwitches_NAME:
			collector.Append(1, schema.FullSwitches_NAME)
		case schema.Switches_SWITCH_PANEL_ID, schema.FullSwitches_SWITCH_PANEL_ID:
			collector.Append(2, schema.FullSwitches_SWITCH_PANEL_ID)
		case schema.Switches_SPACE_GROUP_ID, schema.FullSwitches_SPACE_GROUP_ID:
			collector.Append(3, schema.FullSwitches_SPACE_GROUP_ID)
		case schema.Switches_DISPLAY_ORDER, schema.FullSwitches_DISPLAY_ORDER:
			collector.Append(4, schema.FullSwitches_DISPLAY_ORDER)
		case schema.Switches_ATTRIBUTES, schema.FullSwitches_ATTRIBUTES:
			collector.Append(5, schema.FullSwitches_ATTRIBUTES)
		default:
			return "", nil, fmt.Errorf("%w: %s", ErrInvalidColumn, col)
		}
	}

	keys, fields := collector.Result()
	return keys, fields, nil
}

func (s *Switch) Values(fields []uint8) []any {
	values := make([]any, len(fields))
	for i, f := range fields {
		switch f {
		case 0:
			values[i] = &s.Id
		case 1:
			values[i] = &s.Name
		case 2:
			values[i] = &s.SwitchPanelId
		case 3:
			values[i] = &s.SpaceGroupId
		case 4:
			values[i] = &s.DisplayOrder
		case 5:
			values[i] = &s.Attributes
		}
	}
	return values
}
