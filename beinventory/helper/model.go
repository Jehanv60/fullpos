package helper

import (
	"github.com/Jehanv60/model/domain"
	"github.com/Jehanv60/model/web"
)

func ToProductResponse(product domain.Product) web.ProductResponse {
	return web.ProductResponse{
		Id:           product.Id,
		IdUser:       product.IdUser,
		CodeProd:     product.CodeProd,
		NameProd:     product.NameProd,
		Price:        product.Price,
		SellingPrice: product.SellingPrice,
		Profit:       product.Profit,
		Note:         product.Note,
		Stock:        product.Stock,
		UserCreated:  product.UserCreated,
		CreatedAt:    product.CreatedAt,
		DeletedAt:    product.DeletedAt,
		IsActive:     product.IsActive,
	}
}

func ToPenggunaResponse(pengguna domain.Pengguna) web.UserResponse {
	return web.UserResponse{
		Id:       pengguna.Id,
		User:     pengguna.Pengguna,
		Email:    pengguna.Email,
		Password: pengguna.Sandi,
	}
}

func ToLoginResponse(token string) web.LoginResponse {
	return web.LoginResponse{
		Token: token,
	}
}

func ToProductsResponse(products []domain.Product) []web.ProductResponse {
	var productsResponse []web.ProductResponse
	for _, v := range products {
		productsResponse = append(productsResponse, ToProductResponse(v))
	}
	return productsResponse
}

func ToPenggunaResponses(penggunas []domain.Pengguna) []web.UserResponse {
	var penggunaResponses []web.UserResponse
	for _, penggunass := range penggunas {
		penggunaResponses = append(penggunaResponses, ToPenggunaResponse(penggunass))
	}
	return penggunaResponses
}

func ToTransaksiResponse(transaksi domain.Transaction) web.TransaksiResponse {
	return web.TransaksiResponse{
		Id:            transaksi.Id,
		IdUser:        transaksi.IdUser,
		KodePenjualan: transaksi.KodePenjualan,
		Jumlah:        transaksi.Jumlah,
		Bayar:         transaksi.Bayar,
		Kembali:       transaksi.Kembali,
		Total:         transaksi.Total,
		Tanggal:       transaksi.Tanggal,
		ItemDetailed:  transaksi.ItemDetailed,
	}
}

func ToTransaksiResponses(transaksis []domain.Transaction) []web.TransaksiResponse {
	var transaksiResponses []web.TransaksiResponse
	for _, transaksiss := range transaksis {
		transaksiResponses = append(transaksiResponses, ToTransaksiResponse(transaksiss))
	}
	return transaksiResponses
}
