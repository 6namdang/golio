package models

import "database/sql"

type About struct {
	Id          int16  `json:"id"`
	Name        string `json:"name"`
	Bio         string `json:"bio"`
	Address     string `json:"address"`
	Profile_url string `json:"profile_url"`
}

type AboutModel struct {
	db *sql.DB
}
