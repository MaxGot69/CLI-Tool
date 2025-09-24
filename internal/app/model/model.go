package model

import "time"

type Entry struct {
	ID        string
	Title     string
	Password  string
	CreatedAt time.Time
}
