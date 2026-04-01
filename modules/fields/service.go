package fields

import (
	"context"
	"database/sql"

	"github.com/mikaellpc4/meubaba_server/constants"
	"github.com/mikaellpc4/meubaba_server/types"
)

var _ types.FieldService = (*Service)(nil)

type Service struct {
	db *sql.DB
}

func NewService(db *sql.DB) *Service {
	return &Service{db: db}
}

func (s *Service) Get(types.FieldFilter) ([]types.Field, error) {
	ctx, cancel := context.WithTimeout(context.Background(), constants.DBTimeout)
	defer cancel()

	query := `SELECT id, arena_id, name FROM fields`
	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var fields []types.Field
	for rows.Next() {
		var field types.Field
		err = rows.Scan(
			&field.ID,
			&field.ArenaId,
			&field.Name,
			&field.CreatedAt,
			&field.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		fields = append(fields, field)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}

	return fields, nil
}

func (s *Service) Create(field *types.Field) error {
	ctx, cancel := context.WithTimeout(context.Background(), constants.DBTimeout)
	defer cancel()

	query := `INSERT INTO fields (arena_id, name) VALUES ($1, $2) RETURNING id`
	return s.db.QueryRowContext(ctx, query, field.ArenaId, field.Name).Scan(&field.ID)
}

func (s *Service) Update(field *types.Field) error {
	ctx, cancel := context.WithTimeout(context.Background(), constants.DBTimeout)
	defer cancel()

	query := `UPDATE fields SET arena_id = $1, name = $2 WHERE id = $3`
	result, err := s.db.ExecContext(ctx, query, field.ArenaId, field.Name, field.ID)
	if err != nil {
		return err
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (s *Service) Delete(id int) error {
	ctx, cancel := context.WithTimeout(context.Background(), constants.DBTimeout)
	defer cancel()

	query := `DELETE FROM fields WHERE id = $1`
	result, err := s.db.ExecContext(ctx, query, id)
	if err != nil {
		return err
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return sql.ErrNoRows
	}
	return nil
}
