package sqlite

import (
	"acrocuit/internal/storage/repository"
	"database/sql"
)

func NewSpaceGroups(db *sql.DB) repository.SpaceGroups {
	return &sqliteSpaceGroups{db: db}
}

func NewSpaces(db *sql.DB) repository.Spaces {
	return &sqliteSpaces{db: db}
}

func NewSwitchPanels(db *sql.DB) repository.SwitchPanels {
	return &sqliteSwitchPanels{db: db}
}

func NewSwitches(db *sql.DB) repository.Switches {
	return &sqliteSwitches{db: db}
}

func NewDevices(db *sql.DB) repository.Devices {
	return &sqliteDevices{db: db}
}
