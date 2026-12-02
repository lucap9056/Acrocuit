package postgres

import (
	"acrocuit/internal/models"
	"acrocuit/internal/storage/repository"
	"acrocuit/schema"
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type pgSwitchPanels struct {
	pool *pgxpool.Pool
}

func (panel *pgSwitchPanels) GetSwitchPanels(ctx context.Context, userEmail string, spaceId models.SpaceId, include string) ([]models.SwitchPanel, error) {
	keys, fields, includePosition, err := models.ParseSwitchPanelColumns(include, true)
	if err != nil {
		return nil, err
	}

	query := `SELECT ` + keys + `, ` + schema.FullSpaces_SWITCH_PANELS_REVISION + `, ` + schema.FullSwitchPanels_ATTRIBUTES_VERSION + `
		FROM ` + schema.SwitchPanelsTable + `
		JOIN ` + schema.SpacesTable + ` ON ` + schema.JoinSwitchPanels_Spaces

	if includePosition {
		query += ` LEFT JOIN ` + schema.SwitchPanelPositionsTable + ` ON ` + schema.JoinSwitchPanelPositions_SwitchPanels
	}

	query += ` WHERE ` + schema.FullSwitchPanels_SPACE_ID + ` = $1
		  AND EXISTS (
			  SELECT 1 FROM ` + schema.SpaceGroupACLsTable + `
			  WHERE ` + schema.JoinSpaceGroupACLs_Spaces + `
			    AND ` + schema.FullSpaceGroupACLs_USER_EMAIL + ` IN ($2, $3)
		  )`

	rows, err := panel.pool.Query(ctx, query, spaceId, userEmail, models.PublicAccessEmail)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	switchPanels := make([]models.SwitchPanel, 0)
	for rows.Next() {
		var group models.SwitchPanel
		if err := rows.Scan(append(group.Values(fields), &group.SwitchPanelsRevision, &group.AttributesVersion)...); err != nil {
			return nil, err
		}
		group.Build()
		switchPanels = append(switchPanels, group)
	}

	return switchPanels, rows.Err()
}

func (panel *pgSwitchPanels) GetSwitchPanel(ctx context.Context, userEmail string, switchPanelId models.SwitchPanelId, include string) (*models.SwitchPanel, error) {
	keys, fields, includePosition, err := models.ParseSwitchPanelColumns(include, true)
	if err != nil {
		return nil, err
	}

	query := `SELECT ` + keys + `, ` + schema.FullSpaces_SWITCH_PANELS_REVISION + `, ` + schema.FullSwitchPanels_ATTRIBUTES_VERSION + `
		FROM ` + schema.SwitchPanelsTable + `
		JOIN ` + schema.SpacesTable + ` ON ` + schema.JoinSwitchPanels_Spaces

	if includePosition {
		query += ` LEFT JOIN ` + schema.SwitchPanelPositionsTable + ` ON ` + schema.JoinSwitchPanelPositions_SwitchPanels
	}

	query += ` WHERE ` + schema.FullSwitchPanels_ID + ` = $1
		  AND EXISTS (
			  SELECT 1 FROM ` + schema.SpaceGroupACLsTable + `
			  WHERE ` + schema.JoinSpaceGroupACLs_Spaces + `
			    AND ` + schema.FullSpaceGroupACLs_USER_EMAIL + ` IN ($2, $3)
		  )`

	var group models.SwitchPanel
	err = panel.pool.QueryRow(ctx, query, switchPanelId, userEmail, models.PublicAccessEmail).Scan(append(group.Values(fields), &group.SwitchPanelsRevision, &group.AttributesVersion)...)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, repository.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	group.Build()

	return &group, nil
}

func (panel *pgSwitchPanels) AddSwitchPanel(ctx context.Context, userEmail string, spaceId models.SpaceId, name string, position *models.Position, attributes models.Attributes) (*models.SwitchPanel, error) {
	var posX, posY, posZ *int
	if position != nil {
		posX, posY, posZ = &position.X, &position.Y, &position.Z
	}

	query := `
		WITH permitted AS (
			SELECT ` + schema.FullSpaces_SPACE_GROUP_ID + `
			FROM ` + schema.SpacesTable + `
			JOIN ` + schema.SpaceGroupACLsTable + ` ON ` + schema.JoinSpaceGroupACLs_Spaces + `
			WHERE ` + schema.FullSpaces_ID + ` = $1 AND ` + schema.FullSpaceGroupACLs_USER_EMAIL + ` = $2 AND ` + schema.FilterSpaceGroupACLs_IsEditor + `
			FOR UPDATE OF ` + schema.SpacesTable + `
		),
		inserted_group AS (
			INSERT INTO ` + schema.SwitchPanelsTable + ` (` + schema.SwitchPanels_NAME + `, ` + schema.SwitchPanels_SPACE_ID + `, ` + schema.SwitchPanels_SPACE_GROUP_ID + `, ` + schema.SwitchPanels_ATTRIBUTES + `)
			SELECT $3, $1, ` + schema.SwitchPanels_SPACE_GROUP_ID + `, $7::json FROM permitted
			RETURNING ` + schema.SwitchPanels_ID + `, ` + schema.SwitchPanels_SPACE_GROUP_ID + `, ` + schema.SwitchPanels_ATTRIBUTES_VERSION + `
		),
		inserted_position AS (
			INSERT INTO ` + schema.SwitchPanelPositionsTable + ` (` + schema.SwitchPanelPositions_SWITCH_PANEL_ID + `, ` + schema.SwitchPanelPositions_POSITION_X + `, ` + schema.SwitchPanelPositions_POSITION_Y + `, ` + schema.SwitchPanelPositions_POSITION_Z + `)
			SELECT ` + schema.SwitchPanels_ID + `, $4, $5, $6
			FROM inserted_group
			WHERE $4::integer IS NOT NULL
			RETURNING ` + schema.SwitchPanelPositions_SWITCH_PANEL_ID + `
		),
		bumped AS (
			UPDATE ` + schema.SpacesTable + `
			SET ` + schema.Spaces_SWITCH_PANELS_REVISION + ` = ` + schema.Spaces_SWITCH_PANELS_REVISION + ` + 1
			WHERE ` + schema.Spaces_ID + ` = $1 AND EXISTS (SELECT 1 FROM inserted_group)
			RETURNING ` + schema.Spaces_SWITCH_PANELS_REVISION + `
		)
		SELECT ` + schema.SwitchPanels_ID + `, ` + schema.SwitchPanels_SPACE_GROUP_ID + `, ` + schema.Spaces_SWITCH_PANELS_REVISION + `, ` + schema.SwitchPanels_ATTRIBUTES_VERSION + ` FROM inserted_group, bumped
	`

	group := &models.SwitchPanel{Name: name, SpaceId: spaceId, Position: position, Attributes: attributes}

	err := panel.pool.QueryRow(ctx, query, spaceId, userEmail, name, posX, posY, posZ, attributes).Scan(&group.Id, &group.SpaceGroupId, &group.SwitchPanelsRevision, &group.AttributesVersion)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, repository.ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	group.Build()

	return group, nil
}

func (panel *pgSwitchPanels) SetSwitchPanel(ctx context.Context, userEmail string, switchPanelId models.SwitchPanelId, name *string, attributes models.Attributes, attributesVersion int) (*models.SwitchPanel, error) {
	if attributes != nil && attributesVersion == 0 {
		return nil, repository.ErrNoVersion
	}

	query := `
		WITH permitted AS (
			SELECT ` + schema.FullSwitchPanels_SPACE_ID + `
			FROM ` + schema.SwitchPanelsTable + `
			JOIN ` + schema.SpacesTable + ` ON ` + schema.JoinSwitchPanels_Spaces + `
			JOIN ` + schema.SpaceGroupACLsTable + ` ON ` + schema.JoinSpaceGroupACLs_Spaces + `
			WHERE ` + schema.FullSwitchPanels_ID + ` = $1 AND ` + schema.FullSpaceGroupACLs_USER_EMAIL + ` = $2 AND ` + schema.FilterSpaceGroupACLs_IsEditor + `
			FOR UPDATE OF ` + schema.SpacesTable + `
		),
		permitted_update AS (
			UPDATE ` + schema.SwitchPanelsTable + `
			SET ` + schema.SwitchPanels_NAME + ` = COALESCE($3, ` + schema.SwitchPanels_NAME + `),
				` + schema.SwitchPanels_ATTRIBUTES + ` = COALESCE($4::json, ` + schema.SwitchPanels_ATTRIBUTES + `),
				` + schema.SwitchPanels_ATTRIBUTES_VERSION + ` = ` + schema.SwitchPanels_ATTRIBUTES_VERSION + ` + CASE WHEN $4::json IS NULL THEN 0 ELSE 1 END
			WHERE ` + schema.SwitchPanels_ID + ` = $1 AND EXISTS (SELECT 1 FROM permitted)
				AND ($4::json IS NULL OR ` + schema.SwitchPanels_ATTRIBUTES_VERSION + ` = $5)
			RETURNING ` + models.SWITCH_PANEL_ALL_COLUMNS + `, ` + schema.FullSwitchPanels_ATTRIBUTES_VERSION + `
		),
		bumped AS (
			UPDATE ` + schema.SpacesTable + `
			SET ` + schema.Spaces_SWITCH_PANELS_REVISION + ` = ` + schema.Spaces_SWITCH_PANELS_REVISION + ` + CASE WHEN $3::varchar IS NULL THEN 0 ELSE 1 END
			FROM permitted_update
			WHERE ` + schema.FullSpaces_ID + ` = permitted_update.` + schema.SwitchPanels_SPACE_ID + `
			RETURNING ` + schema.FullSpaces_SWITCH_PANELS_REVISION + `
		)
		SELECT
			true,
			permitted_update.` + schema.SwitchPanels_ID + `,
			permitted_update.` + schema.SwitchPanels_NAME + `,
			permitted_update.` + schema.SwitchPanels_SPACE_ID + `,
			permitted_update.` + schema.SwitchPanels_SPACE_GROUP_ID + `,
			permitted_update.` + schema.SwitchPanels_ATTRIBUTES + `,
			p.` + schema.SwitchPanelPositions_POSITION_X + `,
			p.` + schema.SwitchPanelPositions_POSITION_Y + `,
			p.` + schema.SwitchPanelPositions_POSITION_Z + `,
			bumped.` + schema.Spaces_SWITCH_PANELS_REVISION + `,
			permitted_update.` + schema.SwitchPanels_ATTRIBUTES_VERSION + `
		FROM permitted_update
		CROSS JOIN bumped
		LEFT JOIN ` + schema.SwitchPanelPositionsTable + ` p ON p.` + schema.SwitchPanelPositions_SWITCH_PANEL_ID + ` = permitted_update.` + schema.SwitchPanels_ID + `
		UNION ALL
		SELECT
			false,
			` + models.SWITCH_PANEL_ALL_COLUMNS + `,
			p.` + schema.SwitchPanelPositions_POSITION_X + `,
			p.` + schema.SwitchPanelPositions_POSITION_Y + `,
			p.` + schema.SwitchPanelPositions_POSITION_Z + `,
			` + schema.FullSpaces_SWITCH_PANELS_REVISION + `,
			` + schema.FullSwitchPanels_ATTRIBUTES_VERSION + `
		FROM ` + schema.SwitchPanelsTable + `
		JOIN ` + schema.SpacesTable + ` ON ` + schema.JoinSwitchPanels_Spaces + `
		LEFT JOIN ` + schema.SwitchPanelPositionsTable + ` p ON p.` + schema.SwitchPanelPositions_SWITCH_PANEL_ID + ` = ` + schema.FullSwitchPanels_ID + `
		WHERE ` + schema.FullSwitchPanels_ID + ` = $1 AND EXISTS (SELECT 1 FROM permitted) AND NOT EXISTS (SELECT 1 FROM permitted_update)
	`

	var applied bool
	group := &models.SwitchPanel{Id: switchPanelId}
	values := append([]any{&applied}, group.ValuesWithPosition()...)

	err := panel.pool.QueryRow(ctx, query, switchPanelId, userEmail, name, attributes, attributesVersion).Scan(append(values, &group.SwitchPanelsRevision, &group.AttributesVersion)...)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, repository.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if !applied {
		return nil, repository.ErrStaleVersion
	}

	group.Build()

	return group, nil
}

func (panel *pgSwitchPanels) SetSwitchPanelPosition(ctx context.Context, userEmail string, switchPanelId models.SwitchPanelId, position models.Position) (*models.SwitchPanel, error) {
	query := `
		WITH permitted AS (
			SELECT ` + schema.FullSwitchPanels_SPACE_ID + `
			FROM ` + schema.SwitchPanelsTable + `
			JOIN ` + schema.SpacesTable + ` ON ` + schema.JoinSwitchPanels_Spaces + `
			JOIN ` + schema.SpaceGroupACLsTable + ` ON ` + schema.JoinSpaceGroupACLs_Spaces + `
			WHERE ` + schema.FullSwitchPanels_ID + ` = $1 AND ` + schema.FullSpaceGroupACLs_USER_EMAIL + ` = $2 AND ` + schema.FilterSpaceGroupACLs_IsEditor + `
			FOR UPDATE OF ` + schema.SpacesTable + `
		),
		bumped AS (
			UPDATE ` + schema.SpacesTable + `
			SET ` + schema.Spaces_SWITCH_PANELS_REVISION + ` = ` + schema.Spaces_SWITCH_PANELS_REVISION + ` + 1
			FROM permitted
			WHERE ` + schema.FullSpaces_ID + ` = permitted.` + schema.SwitchPanels_SPACE_ID + `
			RETURNING ` + schema.FullSpaces_SWITCH_PANELS_REVISION + `
		),
		group_row AS (
			SELECT ` + schema.FullSwitchPanels_ID + ` AS id, ` + schema.FullSwitchPanels_NAME + ` AS name, ` + schema.FullSwitchPanels_SPACE_ID + ` AS space_id, ` + schema.FullSwitchPanels_SPACE_GROUP_ID + ` AS space_group_id, ` + schema.FullSwitchPanels_ATTRIBUTES + ` AS attributes, ` + schema.FullSwitchPanels_ATTRIBUTES_VERSION + ` AS attributes_version
			FROM ` + schema.SwitchPanelsTable + `
			WHERE ` + schema.SwitchPanels_ID + ` = $1 AND EXISTS (SELECT 1 FROM permitted)
		),
		upserted_position AS (
			INSERT INTO ` + schema.SwitchPanelPositionsTable + ` (` + schema.SwitchPanelPositions_SWITCH_PANEL_ID + `, ` + schema.SwitchPanelPositions_POSITION_X + `, ` + schema.SwitchPanelPositions_POSITION_Y + `, ` + schema.SwitchPanelPositions_POSITION_Z + `)
			SELECT id, $3, $4, $5
			FROM group_row
			ON CONFLICT (` + schema.SwitchPanelPositions_SWITCH_PANEL_ID + `) DO UPDATE
			SET ` + schema.SwitchPanelPositions_POSITION_X + ` = EXCLUDED.` + schema.SwitchPanelPositions_POSITION_X + `, ` + schema.SwitchPanelPositions_POSITION_Y + ` = EXCLUDED.` + schema.SwitchPanelPositions_POSITION_Y + `, ` + schema.SwitchPanelPositions_POSITION_Z + ` = EXCLUDED.` + schema.SwitchPanelPositions_POSITION_Z + `
			RETURNING ` + schema.SwitchPanelPositions_POSITION_X + `, ` + schema.SwitchPanelPositions_POSITION_Y + `, ` + schema.SwitchPanelPositions_POSITION_Z + `
		)
		SELECT
			group_row.id,
			group_row.name,
			group_row.space_id,
			group_row.space_group_id,
			group_row.attributes,
			upserted_position.` + schema.SwitchPanelPositions_POSITION_X + `,
			upserted_position.` + schema.SwitchPanelPositions_POSITION_Y + `,
			upserted_position.` + schema.SwitchPanelPositions_POSITION_Z + `,
			bumped.` + schema.Spaces_SWITCH_PANELS_REVISION + `,
			group_row.attributes_version
		FROM group_row
		CROSS JOIN bumped
		LEFT JOIN upserted_position ON true
	`

	group := &models.SwitchPanel{Id: switchPanelId}

	err := panel.pool.QueryRow(ctx, query, switchPanelId, userEmail, position.X, position.Y, position.Z).Scan(append(group.ValuesWithPosition(), &group.SwitchPanelsRevision, &group.AttributesVersion)...)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, repository.ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	group.Build()

	return group, nil
}

func (panel *pgSwitchPanels) DelSwitchPanel(ctx context.Context, userEmail string, switchPanelId models.SwitchPanelId) ([]models.SwitchPanel, error) {
	tx, err := panel.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	query := `
		WITH permitted AS (
			SELECT ` + schema.FullSwitchPanels_SPACE_ID + `
			FROM ` + schema.SwitchPanelsTable + `
			JOIN ` + schema.SpacesTable + ` ON ` + schema.JoinSwitchPanels_Spaces + `
			JOIN ` + schema.SpaceGroupACLsTable + ` ON ` + schema.JoinSpaceGroupACLs_Spaces + `
			WHERE ` + schema.FullSwitchPanels_ID + ` = $1 AND ` + schema.FullSpaceGroupACLs_USER_EMAIL + ` = $2 AND ` + schema.FilterSpaceGroupACLs_IsEditor + `
			FOR UPDATE OF ` + schema.SpacesTable + `
		),
		deleted AS (
			DELETE FROM ` + schema.SwitchPanelsTable + `
			WHERE ` + schema.SwitchPanels_ID + ` = $1 AND EXISTS (SELECT 1 FROM permitted)
			RETURNING ` + schema.SwitchPanels_SPACE_ID + `
		)
		UPDATE ` + schema.SpacesTable + `
		SET ` + schema.Spaces_SWITCH_PANELS_REVISION + ` = ` + schema.Spaces_SWITCH_PANELS_REVISION + ` + 1
		FROM deleted
		WHERE ` + schema.FullSpaces_ID + ` = deleted.` + schema.SwitchPanels_SPACE_ID + `
		RETURNING ` + schema.FullSpaces_ID + `, ` + schema.FullSpaces_SWITCH_PANELS_REVISION

	var spaceId models.SpaceId
	var revision int
	err = tx.QueryRow(ctx, query, switchPanelId, userEmail).Scan(&spaceId, &revision)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, repository.ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	remaining := `SELECT ` + models.SWITCH_PANEL_WITH_POSITION_COLUMNS + `, ` + schema.FullSwitchPanels_ATTRIBUTES_VERSION + `
		FROM ` + schema.SwitchPanelsTable + `
		LEFT JOIN ` + schema.SwitchPanelPositionsTable + ` ON ` + schema.JoinSwitchPanelPositions_SwitchPanels + `
		WHERE ` + schema.FullSwitchPanels_SPACE_ID + ` = $1
		ORDER BY ` + schema.FullSwitchPanels_ID

	rows, err := tx.Query(ctx, remaining, spaceId)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	switchPanels := make([]models.SwitchPanel, 0)
	for rows.Next() {
		group := models.SwitchPanel{SwitchPanelsRevision: revision}
		if err := rows.Scan(append(group.ValuesWithPosition(), &group.AttributesVersion)...); err != nil {
			return nil, err
		}
		group.Build()
		switchPanels = append(switchPanels, group)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return switchPanels, tx.Commit(ctx)
}
