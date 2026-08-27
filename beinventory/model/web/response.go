package web

import (
	"encoding/json"
	"time"
)

type ProductResponse struct {
	Id           int        `json:"id"`
	IdUser       int        `json:"iduser"`
	CodeProd     string     `json:"codeprod"`
	NameProd     string     `json:"nameprod"`
	Price        int        `json:"price"`
	SellingPrice int        `json:"sellingprice"`
	Profit       int        `json:"profit"`
	Note         string     `json:"note"`
	Stock        int        `json:"stock"`
	UserCreated  string     `json:"usercreated"`
	CreatedAt    time.Time  `json:"createdat"`
	DeletedAt    *time.Time `json:"deletedat"`
	IsActive     bool       `json:"isactive"`
}

type UserResponse struct {
	Id       int    `json:"id"`
	User     string `json:"pengguna"`
	Email    string `json:"email"`
	Password string `json:"sandi"`
}

type TransaksiResponse struct {
	Id            int             `json:"id"`
	IdUser        int             `json:"iduser"`
	KodePenjualan string          `json:"kodepenjualan"`
	Jumlah        int             `json:"jumlah"`
	Bayar         int             `json:"bayar"`
	Kembali       int             `json:"kembali"`
	Total         int             `json:"total"`
	Tanggal       string          `json:"tanggal"`
	ItemDetailed  json.RawMessage `json:"itemdetailed"`
}

type LoginResponse struct {
	Token string
}
