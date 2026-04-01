package arenas

import (
	"context"
	"database/sql"

	"github.com/mikaellpc4/meubaba_server/constants"
	"github.com/mikaellpc4/meubaba_server/types"
)

var _ types.ArenaService = (*Service)(nil)

type Service struct {
	db *sql.DB
}

func NewService(db *sql.DB) *Service {
	return &Service{db: db}
}

func (s *Service) Get(types.ArenaFilters) ([]types.Arena, error) {
	ctx, cancel := context.WithTimeout(context.Background(), constants.DBTimeout)
	defer cancel()

	query := `SELECT id, name, location FROM arenas`
	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var arenas []types.Arena
	for rows.Next() {
		var arena types.Arena
		err = rows.Scan(&arena.ID, &arena.Name, &arena.Location, &arena.CreatedAt, &arena.UpdatedAt)
		if err != nil {
			return nil, err
		}
		arenas = append(arenas, arena)
	}
	return arenas, rows.Err()
}

func (s *Service) Create(arena *types.Arena) error {
	ctx, cancel := context.WithTimeout(context.Background(), constants.DBTimeout)
	defer cancel()

	query := `INSERT INTO arenas (name, location) VALUES ($1, $2) RETURNING id`
	return s.db.QueryRowContext(ctx, query, arena.Name, arena.Location).Scan(&arena.ID)
}

func (s *Service) Update(arena *types.Arena) error {
	ctx, cancel := context.WithTimeout(context.Background(), constants.DBTimeout)
	defer cancel()

	query := `UPDATE arenas SET name = $1, location = $2 WHERE id = $3`
	res, err := s.db.ExecContext(ctx, query, arena.Name, arena.Location, arena.ID)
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

	query := `DELETE FROM arenas WHERE id = $1`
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
