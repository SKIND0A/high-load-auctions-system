package entity

import "time"

type Account struct {
	ID                  string
	Email               string
	PasswordHash        string
	Balance             int64
	LockedBalance       int64
	CreatedAt, UpdateAt time.Time
}
