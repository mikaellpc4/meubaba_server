package types

import "time"

type ArenaService interface {
	Get(ArenaFilters) ([]Arena, error)
	Create(*Arena) error
	Update(*Arena) error
}

type Arena struct {
	ID             int       `json:"id"`
	Name           string    `json:"name"`
	Location       string    `json:"location"`
	NetworkAddress string    `json:"network_address"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type ArenaFilters struct {
	ID        *int       `json:"id,omitempty"`
	Name      *string    `json:"name,omitempty"`
	Location  *string    `json:"location,omitempty"`
	CreatedAt *time.Time `json:"created_at,omitempty"`
	UpdatedAt *time.Time `json:"updated_at,omitempty"`
}
