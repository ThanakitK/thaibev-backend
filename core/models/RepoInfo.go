package models

import "time"

type RepoInfoModel struct {
	Id          int
	Name        string
	Address     string
	DateOfBirth time.Time
}

type RepoCreateInfoModel struct {
	Id          int
	Name        string
	Address     string
	DateOfBirth time.Time
}
