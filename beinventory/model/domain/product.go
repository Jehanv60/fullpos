package domain

import "time"

type Product struct {
	Id           int
	IdUser       int
	CodeProd     string
	NameProd     string
	Price        int
	SellingPrice int
	Profit       int
	Note         string
	Stock        int
	UserCreated  string
	CreatedAt    time.Time
	DeletedAt    *time.Time
	IsActive     bool
}
