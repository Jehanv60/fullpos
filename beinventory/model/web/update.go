package web

type ProductUpdate struct {
	Id           int    `validate:"required"`
	CodeProd     string `validate:"required,max=100,min=1,alphanum" json:"codeprod"`
	SellingPrice int    `validate:"required,gte=1" json:"sellingprice"`
	NameProd     string `validate:"required,max=255,min=1,alphanumdash" json:"nameprod"`
	Price        int    `validate:"required,gte=1" json:"price"`
	Profit       int    `validate:"gte=1" json:"profit"`
	Note         string `validate:"required,max=100,min=1,alphanumdash" json:"note"`
	Stock        int    `validate:"required,gte=1" json:"stock"`
	IdUser       int    `json:"iduser"`
}

type PenggunaUpdate struct {
	Id       int    `validate:"required"`
	Pengguna string `validate:"required,max=100,min=1,alphanumdash" json:"pengguna"`
	Email    string `validate:"required,email" json:"email"`
	Sandi    string `validate:"required,max=100,min=1,alphanumdash" json:"sandi"`
}
