package types

import (
	"context"
	"database/sql"
	"time"
)

type GameService interface {
	Get(GameFilter) ([]Game, error)
	Create(context.Context, *sql.Tx, *Game) error
	Update(context.Context, *Game) error
	Schedule(context.Context, *Game) error
	Delete(id int) error
}

type Game struct {
	ID        int       `json:"id"`
	FieldId   int       `json:"field_id"`
	Status    string    `json:"status"`
	StartTime time.Time `json:"start_time"`
	EndTime   time.Time `json:"end_time"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type GameFilter struct {
	ID        *int       `json:"id,omitempty"`
	FieldId   int        `json:"field_id"`
	Status    *string    `json:"status,omitempty"`
	StartTime *time.Time `json:"start_time,omitempty"`
	EndTime   *time.Time `json:"end_time,omitempty"`
	CreatedAt *time.Time `json:"created_at,omitempty"`
	UpdatedAt *time.Time `json:"updated_at,omitempty"`
	Page      int        `json:"page,omitempty"`
	PageSize  int        `json:"page_size,omitempty"`
}
