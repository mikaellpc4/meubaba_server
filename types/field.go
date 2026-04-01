package types

import "time"

type FieldService interface {
	Get(FieldFilter) ([]Field, error)
	Create(*Field) error
	Update(*Field) error
}

type Field struct {
	ID        int       `json:"id"`
	ArenaId   int       `json:"arena_id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type FieldFilter struct {
	ID        *int       `json:"id,omitempty"`
	ArenaId   *int       `json:"arena_id,omitempty"`
	Name      *string    `json:"name,omitempty"`
	CreatedAt *time.Time `json:"created_at,omitempty"`
	UpdatedAt *time.Time `json:"updated_at,omitempty"`
}
