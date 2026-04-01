package cameras

import (
	"context"
	"database/sql"

	"github.com/mikaellpc4/meubaba_server/constants"
	"github.com/mikaellpc4/meubaba_server/types"
)

var _ types.CameraService = (*Service)(nil)

type Service struct {
	db *sql.DB
}

func NewService(db *sql.DB) *Service {
	return &Service{db: db}
}

func (s *Service) Get(types.CameraFilter) ([]types.Camera, error) {
	ctx, cancel := context.WithTimeout(context.Background(), constants.DBTimeout)
	defer cancel()

	query := `SELECT id, field_id, name, ip, port, channel, username, password FROM cameras`
	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var cameras []types.Camera
	for rows.Next() {
		var camera types.Camera
		err = rows.Scan(
			&camera.ID,
			&camera.FieldId,
			&camera.Name,
			&camera.Ip,
			&camera.Port,
			&camera.Channel,
			&camera.Username,
			&camera.Password,
			&camera.CreatedAt,
			&camera.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		cameras = append(cameras, camera)
	}
	return cameras, rows.Err()
}

func (s *Service) Create(camera *types.Camera) error {
	ctx, cancel := context.WithTimeout(context.Background(), constants.DBTimeout)
	defer cancel()

	query := `
		INSERT INTO cameras (field_id, name, ip, port, channel, username, password) 
		VALUES ($1, $2, $3, $4, $5, $6, $7) 
		RETURNING id`

	return s.db.QueryRowContext(
		ctx,
		query,
		camera.FieldId,
		camera.Name,
		camera.Ip,
		camera.Port,
		camera.Channel,
		camera.Username,
		camera.Password,
	).Scan(&camera.ID)
}

func (s *Service) Update(camera *types.Camera) error {
	ctx, cancel := context.WithTimeout(context.Background(), constants.DBTimeout)
	defer cancel()

	query := `
		UPDATE cameras 
		SET field_id = $1, name = $2, ip = $3, port = $4, channel = $5, username = $6, password = $7 
		WHERE id = $8`

	res, err := s.db.ExecContext(
		ctx,
		query,
		camera.FieldId,
		camera.Name,
		camera.Ip,
		camera.Port,
		camera.Channel,
		camera.Username,
		camera.Password,
		camera.ID,
	)
	if err != nil {
		return err
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (s *Service) Delete(id int) error {
	ctx, cancel := context.WithTimeout(context.Background(), constants.DBTimeout)
	defer cancel()

	query := `DELETE FROM cameras WHERE id = $1`
	res, err := s.db.ExecContext(ctx, query, id)
	if err != nil {
		return err
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return sql.ErrNoRows
	}
	return nil
}
