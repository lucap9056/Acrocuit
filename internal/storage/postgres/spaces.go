package postgres

import (
	"acrocuit/internal/models"
	"acrocuit/internal/storage/repository"
	"acrocuit/schema"
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type pgSpaces struct {
	pool *pgxpool.Pool
}

func (s *pgSpaces) GetSpaces(ctx context.Context, userEmail string, spaceGroupId models.SpaceGroupId, include string) ([]models.Space, error) {
	keys, fields, err := models.ParseSpaceColumns(include)
	if err != nil {
		return nil, err
	}

	query := `SELECT ` + keys + `, ` + schema.FullSpaceGroups_SPACES_REVISION + `
		FROM ` + schema.SpacesTable + `
		JOIN ` + schema.SpaceGroupsTable + ` ON ` + schema.JoinSpaces_SpaceGroups + `
		WHERE ` + schema.FullSpaces_SPACE_GROUP_ID + ` = $1
			AND EXISTS (
				SELECT 1 FROM ` + schema.SpaceGroupACLsTable + `
				WHERE ` + schema.JoinSpaceGroupACLs_Spaces + `
					AND ` + schema.FullSpaceGroupACLs_USER_EMAIL + ` IN($2, $3)
			)
		ORDER BY ` + schema.FullSpaces_DISPLAY_ORDER

	rows, err := s.pool.Query(ctx, query, spaceGroupId, userEmail, models.PublicAccessEmail)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	spaces := make([]models.Space, 0)
	for rows.Next() {
		var space models.Space
		if err := rows.Scan(append(space.Values(fields), &space.SpacesRevision)...); err != nil {
			return nil, err
		}
		space.Build()
		spaces = append(spaces, space)
	}

	return spaces, rows.Err()
}

func (s *pgSpaces) GetSpace(ctx context.Context, userEmail string, spaceId models.SpaceId, include string) (*models.Space, error) {
	keys, fields, err := models.ParseSpaceColumns(include)
	if err != nil {
		return nil, err
	}

	query := `SELECT ` + keys + `, ` + schema.FullSpaceGroups_SPACES_REVISION + `
        FROM ` + schema.SpacesTable + `
        JOIN ` + schema.SpaceGroupsTable + ` ON ` + schema.JoinSpaces_SpaceGroups + `
        WHERE ` + schema.FullSpaces_ID + ` = $1
            AND EXISTS (
                SELECT 1 FROM ` + schema.SpaceGroupACLsTable + `
                WHERE ` + schema.JoinSpaceGroupACLs_Spaces + `
                    AND ` + schema.FullSpaceGroupACLs_USER_EMAIL + ` IN ($2, $3)
            )`

	var space models.Space
	err = s.pool.QueryRow(ctx, query, spaceId, userEmail, models.PublicAccessEmail).Scan(append(space.Values(fields), &space.SpacesRevision)...)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, repository.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	space.Build()

	return &space, nil
}

func (s *pgSpaces) AddSpace(ctx context.Context, userEmail string, spaceGroupId models.SpaceGroupId, name string) (*models.Space, error) {
	query := `
		WITH permitted AS (
			SELECT 1
			FROM ` + schema.SpaceGroupsTable + `
			WHERE ` + schema.FullSpaceGroups_ID + ` = $1
			  AND EXISTS (
				  SELECT 1 FROM ` + schema.SpaceGroupACLsTable + `
				  WHERE ` + schema.JoinSpaceGroupACLs_SpaceGroups + `
				    AND ` + schema.FullSpaceGroupACLs_USER_EMAIL + ` = $2
				    AND ` + schema.FilterSpaceGroupACLs_IsEditor + `
			  )
			FOR UPDATE
		),
		next_order AS (
			SELECT COALESCE(MAX(` + schema.Spaces_DISPLAY_ORDER + `), 0) + 1 AS ` + schema.Spaces_DISPLAY_ORDER + `
			FROM ` + schema.SpacesTable + `
			WHERE ` + schema.Spaces_SPACE_GROUP_ID + ` = $1
		),
		inserted AS (
			INSERT INTO ` + schema.SpacesTable + ` (` + schema.Spaces_NAME + `, ` + schema.Spaces_SPACE_GROUP_ID + `, ` + schema.Spaces_DISPLAY_ORDER + `, ` + schema.Spaces_BACKGROUND_IMAGE_UPDATED_AT + `)
			SELECT $3, $1, next_order.` + schema.Spaces_DISPLAY_ORDER + `, 0
			FROM permitted, next_order
			RETURNING ` + schema.Spaces_ID + `, ` + schema.Spaces_DISPLAY_ORDER + `
		),
		bumped AS (
			UPDATE ` + schema.SpaceGroupsTable + `
			SET ` + schema.SpaceGroups_SPACES_REVISION + ` = ` + schema.SpaceGroups_SPACES_REVISION + ` + 1
			WHERE ` + schema.SpaceGroups_ID + ` = $1 AND EXISTS (SELECT 1 FROM inserted)
			RETURNING ` + schema.SpaceGroups_SPACES_REVISION + `
		)
		SELECT ` + schema.Spaces_ID + `, ` + schema.Spaces_DISPLAY_ORDER + `, ` + schema.SpaceGroups_SPACES_REVISION + ` FROM inserted, bumped
	`

	space := &models.Space{Name: name, SpaceGroupId: spaceGroupId}

	err := s.pool.QueryRow(ctx, query, spaceGroupId, userEmail, name).
		Scan(&space.Id, &space.DisplayOrder, &space.SpacesRevision)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, repository.ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	space.Build()

	return space, nil
}

func (s *pgSpaces) SetSpace(ctx context.Context, userEmail string, spaceId models.SpaceId, name *string) (*models.Space, error) {
	query := `
		WITH permitted AS (
			SELECT ` + schema.FullSpaces_SPACE_GROUP_ID + `
			FROM ` + schema.SpacesTable + `
			JOIN ` + schema.SpaceGroupsTable + ` ON ` + schema.JoinSpaces_SpaceGroups + `
			JOIN ` + schema.SpaceGroupACLsTable + ` ON ` + schema.JoinSpaceGroupACLs_Spaces + `
			WHERE ` + schema.FullSpaces_ID + ` = $1 AND ` + schema.FullSpaceGroupACLs_USER_EMAIL + ` = $2 AND ` + schema.FilterSpaceGroupACLs_IsEditor + `
			FOR UPDATE OF ` + schema.SpaceGroupsTable + `
		),
		bumped AS (
			UPDATE ` + schema.SpaceGroupsTable + `
			SET ` + schema.SpaceGroups_SPACES_REVISION + ` = ` + schema.SpaceGroups_SPACES_REVISION + ` + CASE WHEN $3::varchar IS NULL THEN 0 ELSE 1 END
			FROM permitted
			WHERE ` + schema.FullSpaceGroups_ID + ` = permitted.` + schema.Spaces_SPACE_GROUP_ID + `
			RETURNING ` + schema.FullSpaceGroups_SPACES_REVISION + `
		),
		updated AS (
			UPDATE ` + schema.SpacesTable + `
			SET ` + schema.Spaces_NAME + ` = COALESCE($3, ` + schema.Spaces_NAME + `)
			WHERE ` + schema.Spaces_ID + ` = $1 AND EXISTS (SELECT 1 FROM permitted)
			RETURNING ` + models.SPACE_ALL_COLUMNS + `
		)
		SELECT
			updated.` + schema.Spaces_ID + `,
			updated.` + schema.Spaces_NAME + `,
			updated.` + schema.Spaces_SPACE_GROUP_ID + `,
			updated.` + schema.Spaces_DISPLAY_ORDER + `,
			updated.` + schema.Spaces_BACKGROUND_IMAGE_UPDATED_AT + `,
			bumped.` + schema.SpaceGroups_SPACES_REVISION + `
		FROM updated
		CROSS JOIN bumped
	`

	space := &models.Space{}
	err := s.pool.QueryRow(ctx, query, spaceId, userEmail, name).
		Scan(&space.Id, &space.Name, &space.SpaceGroupId, &space.DisplayOrder, &space.BackgroundImageUpdatedAt, &space.SpacesRevision)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, repository.ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	space.Build()

	return space, nil
}

func (s *pgSpaces) MoveSpace(ctx context.Context, userEmail string, spaceId models.SpaceId, displayOrder, fromDisplayOrder int) ([]models.Space, error) {
	query := `SELECT ` + schema.FnMoveSpace_OUTPUTS + ` FROM ` + schema.FnMoveSpace + `($1, $2, $3, $4)`

	rows, err := s.pool.Query(ctx, query, userEmail, spaceId, displayOrder, fromDisplayOrder)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	spaces := make([]models.Space, 0)
	for rows.Next() {
		var space models.Space
		if err := rows.Scan(&space.Id, &space.Name, &space.SpaceGroupId, &space.DisplayOrder, &space.BackgroundImageUpdatedAt, &space.SpacesRevision); err != nil {
			return nil, err
		}
		space.Build()
		spaces = append(spaces, space)
	}
	err = rows.Err()
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == schema.FnMoveSpace_ERR_ORDER_MISMATCH {
		return nil, repository.ErrConflict
	}
	if err != nil {
		return nil, err
	}

	if len(spaces) == 0 {
		return nil, repository.ErrNotFound
	}

	return spaces, nil
}

func (s *pgSpaces) DelSpace(ctx context.Context, userEmail string, spaceId models.SpaceId) ([]models.Space, error) {
	query := `SELECT ` + schema.FnDelSpace_OUTPUTS + ` FROM ` + schema.FnDelSpace + `($1, $2)`

	rows, err := s.pool.Query(ctx, query, userEmail, spaceId)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	spaces := make([]models.Space, 0)
	for rows.Next() {
		var space models.Space
		if err := rows.Scan(&space.Id, &space.Name, &space.SpaceGroupId, &space.DisplayOrder, &space.BackgroundImageUpdatedAt, &space.SpacesRevision); err != nil {
			return nil, err
		}
		space.Build()
		spaces = append(spaces, space)
	}

	err = rows.Err()
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == schema.FnDelSpace_ERR_NOT_FOUND {
		return nil, repository.ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	return spaces, nil
}

func (s *pgSpaces) GetSpaceBackgroundImage(ctx context.Context, userEmail string, spaceId models.SpaceId) (*models.BackgroundImage, error) {
	query := `
		SELECT ` + schema.FullSpaceBackgroundImages_CONTENT_TYPE + `, ` + schema.FullSpaceBackgroundImages_DATA + `, ` + schema.FullSpaces_BACKGROUND_IMAGE_UPDATED_AT + `
		FROM ` + schema.SpaceBackgroundImagesTable + `
		JOIN ` + schema.SpacesTable + ` ON ` + schema.JoinSpaceBackgroundImages_Spaces + `
		WHERE ` + schema.FullSpaces_ID + ` = $1
		  AND EXISTS (
			  SELECT 1 FROM ` + schema.SpaceGroupACLsTable + `
			  WHERE ` + schema.JoinSpaceGroupACLs_Spaces + `
			    AND ` + schema.FullSpaceGroupACLs_USER_EMAIL + ` IN ($2, $3)
		  )
	`

	image := &models.BackgroundImage{}
	err := s.pool.QueryRow(ctx, query, spaceId, userEmail, models.PublicAccessEmail).Scan(&image.ContentType, &image.Data, &image.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, repository.ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	return image, nil
}

func (s *pgSpaces) SetSpaceBackgroundImage(ctx context.Context, userEmail string, spaceId models.SpaceId, contentType string, data []byte) (*models.Space, error) {
	query := `
		WITH permitted AS (
			SELECT ` + schema.FullSpaces_SPACE_GROUP_ID + `
			FROM ` + schema.SpacesTable + `
			JOIN ` + schema.SpaceGroupsTable + ` ON ` + schema.JoinSpaces_SpaceGroups + `
			JOIN ` + schema.SpaceGroupACLsTable + ` ON ` + schema.JoinSpaceGroupACLs_Spaces + `
			WHERE ` + schema.FullSpaces_ID + ` = $1 AND ` + schema.FullSpaceGroupACLs_USER_EMAIL + ` = $2 AND ` + schema.FilterSpaceGroupACLs_IsEditor + `
			FOR UPDATE OF ` + schema.SpaceGroupsTable + `
		),
		bumped AS (
			UPDATE ` + schema.SpaceGroupsTable + `
			SET ` + schema.SpaceGroups_SPACES_REVISION + ` = ` + schema.SpaceGroups_SPACES_REVISION + ` + 1
			FROM permitted
			WHERE ` + schema.FullSpaceGroups_ID + ` = permitted.` + schema.Spaces_SPACE_GROUP_ID + `
			RETURNING ` + schema.FullSpaceGroups_SPACES_REVISION + `
		),
		upserted AS (
			INSERT INTO ` + schema.SpaceBackgroundImagesTable + ` (` + schema.SpaceBackgroundImages_SPACE_ID + `, ` + schema.SpaceBackgroundImages_CONTENT_TYPE + `, ` + schema.SpaceBackgroundImages_DATA + `)
			SELECT $1, $3::text, $4::bytea FROM permitted
			ON CONFLICT (` + schema.SpaceBackgroundImages_SPACE_ID + `) DO UPDATE
			SET ` + schema.SpaceBackgroundImages_CONTENT_TYPE + ` = EXCLUDED.` + schema.SpaceBackgroundImages_CONTENT_TYPE + `, ` + schema.SpaceBackgroundImages_DATA + ` = EXCLUDED.` + schema.SpaceBackgroundImages_DATA + `
		),
		updated AS (
			UPDATE ` + schema.SpacesTable + `
			SET ` + schema.Spaces_BACKGROUND_IMAGE_UPDATED_AT + ` = $5
			WHERE ` + schema.Spaces_ID + ` = $1 AND EXISTS (SELECT 1 FROM permitted)
			RETURNING ` + models.SPACE_ALL_COLUMNS + `
		)
		SELECT
			updated.` + schema.Spaces_ID + `,
			updated.` + schema.Spaces_NAME + `,
			updated.` + schema.Spaces_SPACE_GROUP_ID + `,
			updated.` + schema.Spaces_DISPLAY_ORDER + `,
			updated.` + schema.Spaces_BACKGROUND_IMAGE_UPDATED_AT + `,
			bumped.` + schema.SpaceGroups_SPACES_REVISION + `
		FROM updated
		CROSS JOIN bumped
	`

	space := &models.Space{}
	err := s.pool.QueryRow(ctx, query, spaceId, userEmail, contentType, data, time.Now().UnixMilli()).
		Scan(&space.Id, &space.Name, &space.SpaceGroupId, &space.DisplayOrder, &space.BackgroundImageUpdatedAt, &space.SpacesRevision)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, repository.ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	space.Build()

	return space, nil
}

func (s *pgSpaces) DelSpaceBackgroundImage(ctx context.Context, userEmail string, spaceId models.SpaceId) (*models.Space, error) {
	query := `
		WITH permitted AS (
			SELECT ` + schema.FullSpaces_SPACE_GROUP_ID + `
			FROM ` + schema.SpacesTable + `
			JOIN ` + schema.SpaceGroupsTable + ` ON ` + schema.JoinSpaces_SpaceGroups + `
			JOIN ` + schema.SpaceGroupACLsTable + ` ON ` + schema.JoinSpaceGroupACLs_Spaces + `
			WHERE ` + schema.FullSpaces_ID + ` = $1 AND ` + schema.FullSpaceGroupACLs_USER_EMAIL + ` = $2 AND ` + schema.FilterSpaceGroupACLs_IsEditor + `
			FOR UPDATE OF ` + schema.SpaceGroupsTable + `
		),
		deleted AS (
			DELETE FROM ` + schema.SpaceBackgroundImagesTable + `
			WHERE ` + schema.SpaceBackgroundImages_SPACE_ID + ` = $1 AND EXISTS (SELECT 1 FROM permitted)
			RETURNING ` + schema.SpaceBackgroundImages_SPACE_ID + `
		),
		bumped AS (
			UPDATE ` + schema.SpaceGroupsTable + `
			SET ` + schema.SpaceGroups_SPACES_REVISION + ` = ` + schema.SpaceGroups_SPACES_REVISION + ` + 1
			FROM permitted, deleted
			WHERE ` + schema.FullSpaceGroups_ID + ` = permitted.` + schema.Spaces_SPACE_GROUP_ID + `
			RETURNING ` + schema.FullSpaceGroups_SPACES_REVISION + `
		),
		updated AS (
			UPDATE ` + schema.SpacesTable + `
			SET ` + schema.Spaces_BACKGROUND_IMAGE_UPDATED_AT + ` = 0
			FROM deleted
			WHERE ` + schema.FullSpaces_ID + ` = deleted.` + schema.SpaceBackgroundImages_SPACE_ID + `
			RETURNING ` + models.SPACE_ALL_COLUMNS + `
		)
		SELECT
			updated.` + schema.Spaces_ID + `,
			updated.` + schema.Spaces_NAME + `,
			updated.` + schema.Spaces_SPACE_GROUP_ID + `,
			updated.` + schema.Spaces_DISPLAY_ORDER + `,
			updated.` + schema.Spaces_BACKGROUND_IMAGE_UPDATED_AT + `,
			bumped.` + schema.SpaceGroups_SPACES_REVISION + `
		FROM updated
		CROSS JOIN bumped
	`

	space := &models.Space{}
	err := s.pool.QueryRow(ctx, query, spaceId, userEmail).
		Scan(&space.Id, &space.Name, &space.SpaceGroupId, &space.DisplayOrder, &space.BackgroundImageUpdatedAt, &space.SpacesRevision)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, repository.ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	space.Build()

	return space, nil
}
