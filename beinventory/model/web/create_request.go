package web

import (
	"encoding/json"
)

// alphanumdash berada di util validator.go
type ProductCreateRequest struct {
	CodeProd     string `validate:"required,max=100,min=1,alphanum" json:"codeprod"`
	SellingPrice int    `validate:"required,gte=1" json:"sellingprice"`
	NameProd     string `validate:"required,max=255,min=1,alphanumdash" json:"nameprod"`
	Price        int    `validate:"required,gte=1" json:"price"`
	// Profit       int        `json:"profit"`
	Note  string `validate:"required,max=100,min=1,alphanumdash" json:"note"`
	Stock int    `validate:"required,gte=1" json:"stock"`
	// UserCreated string     `json:"usercreated"`
	// CreatedAt   time.Time  `json:"createdat"`
	// DeletedAt   *time.Time `json:"deletedat"`
	// IsActive    bool       `json:"isactive"`
}

type PenggunaCreateRequest struct {
	Pengguna string `validate:"required,max=100,min=1,alphanum" json:"pengguna"`
	Email    string `validate:"required,email" json:"email"`
	Sandi    string `validate:"required,max=100,min=1,alphanum" json:"sandi"`
}

type TransactionCreateRequest struct {
	Barang json.RawMessage `validate:"required" json:"kodebarang"`
	Bayar  int             `validate:"required,gte=0,lte=1000000000" json:"bayar"`
	// IdUser        int             `json:"iduser"`
	// KodePenjualan string          `validate:"required,max=100,min=1,alphanum" json:"kodepenjualan"`
	// Jumlah        int             `validate:"required,gte=1" json:"jumlah"`
	// Kembali       int             `validate:"required,gte=1" json:"kembali"`
	// Total         int             `validate:"required,gte=1" json:"total"`
	// Tanggal       string          `json:"tanggal"`
	// ItemDetailed  json.RawMessage `json:"itemdetailed"`
}
