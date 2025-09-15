package models

import "time"

type News struct {
	Id         int16     `json:"id"`
	Title      string    `json:"title"`
	Created_at time.Time `json:"created_at"`
}
