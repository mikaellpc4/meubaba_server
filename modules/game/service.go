package game

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"

	"github.com/mikaellpc4/meubaba_server/clients/replayManager"
	"github.com/mikaellpc4/meubaba_server/constants"
	"github.com/mikaellpc4/meubaba_server/modules/arenas"
	"github.com/mikaellpc4/meubaba_server/modules/cameras"
	"github.com/mikaellpc4/meubaba_server/modules/fields"
	"github.com/mikaellpc4/meubaba_server/types"
)

var _ types.GameService = (*Service)(nil)

type Service struct {
	db            *sql.DB
	cameraService *cameras.Service
	arenaService  *arenas.Service
	fieldService  *fields.Service
}

func NewService(
	db *sql.DB,
	cameraService *cameras.Service,
	arenaService *arenas.Service,
) *Service {
	return &Service{db: db, cameraService: cameraService, arenaService: arenaService}
}

func (s *Service) Get(filter types.GameFilter) ([]types.Game, error) {
	ctx, cancel := context.WithTimeout(context.Background(), constants.DBTimeout)
	defer cancel()

	query := `SELECT id, arena_id, name FROM games`
	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var games []types.Game
	for rows.Next() {
		var game types.Game
		err = rows.Scan(
			&game.ID,
			&game.FieldId,
			&game.Status,
			&game.StartTime,
			&game.EndTime,
		)
		if err != nil {
			return nil, err
		}
		games = append(games, game)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}

	return games, nil
}

func (s *Service) Create(ctx context.Context, tx *sql.Tx, game *types.Game) error {
	if game.Status == "" {
		game.Status = constants.StatusPending
	}

	ctx, cancel := context.WithTimeout(ctx, constants.DBTimeout)
	defer cancel()

	query := `INSERT INTO games (game_id, cam_id, rtsp_url, status, start_time, end_time) VALUES ($1, $2, $3, $4, $5, $6) RETURNING id`
	return tx.QueryRowContext(ctx, query,
		game.FieldId,
		game.Status,
		game.StartTime,
		game.EndTime,
	).Scan(&game.ID)
}

func (s *Service) Update(ctx context.Context, game *types.Game) error {
	ctx, cancel := context.WithTimeout(ctx, constants.DBTimeout)
	defer cancel()

	query := `UPDATE game SET field_id = $1, status = $2, start_time = $3, end_time = $4 WHERE id = $5`
	result, err := s.db.ExecContext(ctx, query,
		game.FieldId,
		game.Status,
		game.StartTime,
		game.EndTime,
		game.ID,
	)
	if err != nil {
		return err
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (s *Service) Schedule(ctx context.Context, game *types.Game) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if err := s.Create(ctx, tx, game); err != nil {
		return err
	}

	cameraFilter := types.CameraFilter{FieldId: &game.FieldId}
	cameras, err := s.cameraService.Get(cameraFilter)
	if err != nil {
		return err
	}

	fieldFilter := types.FieldFilter{ID: &game.FieldId}
	fields, err := s.fieldService.Get(fieldFilter)
	field := fields[0]

	arenaFilter := types.ArenaFilters{ID: &field.ArenaId}
	arenas, err := s.arenaService.Get(arenaFilter)
	arena := arenas[0]

	replayClient := replayManager.NewReplayClient(arena.NetworkAddress)
	bulkRecord := []replayManager.RecordRequest{}
	for _, camera := range cameras {
		encodedPassword := url.PathEscape(camera.Password)
		rtspUrl := fmt.Sprintf("rtsp://%s:%s@%s",
			camera.Username,
			encodedPassword,
			camera.Ip,
		)
		gameRequest := replayManager.RecordRequest{
			RtspURL:   rtspUrl,
			GameID:    game.ID,
			CamID:     camera.ID,
			StartTime: game.StartTime,
			EndTime:   game.EndTime,
		}

		bulkRecord = append(bulkRecord, gameRequest)
	}
	if err := replayClient.ScheduleRecord(bulkRecord); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}

	game.Status = constants.StatusScheduled
	if err := s.Update(ctx, game); err != nil {
		return err
	}

	return nil
}

func (s *Service) Delete(id int) error {
	ctx, cancel := context.WithTimeout(context.Background(), constants.DBTimeout)
	defer cancel()

	query := `DELETE FROM games WHERE id = $1`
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
