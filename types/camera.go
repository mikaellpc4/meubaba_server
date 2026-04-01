package types

import "time"

type CameraService interface {
	Get(CameraFilter) ([]Camera, error)
	Create(*Camera) error
	Update(*Camera) error
}

type Camera struct {
	ID        int       `json:"id"`
	FieldId   int       `json:"field"`
	Name      string    `json:"name"`
	Ip        string    `json:"ip"`
	Port      int       `json:"port"`
	Channel   int       `json:"channel"`
	Username  string    `json:"username"`
	Password  string    `json:"-"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type CameraFilter struct {
	ID        *int       `json:"id,omitempty"`
	FieldId   *int       `json:"field,omitempty"`
	Name      *string    `json:"name,omitempty"`
	CreatedAt *time.Time `json:"created_at,omitempty"`
	UpdatedAt *time.Time `json:"updated_at,omitempty"`
}
