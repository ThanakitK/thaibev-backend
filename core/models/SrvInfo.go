package models

type SrvInfoModel struct {
	Id          string
	Name        string
	Address     string
	DateOfBirth string
}

type SrvCreateInfoModel struct {
	Name        string
	Address     string
	DateOfBirth string
}
