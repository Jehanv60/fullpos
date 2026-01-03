package service

import (
	"context"

	"github.com/Jehanv60/model/web"
)

type ProductService interface {
	Create(ctx context.Context, request web.ProductCreateRequest, idUser int) web.ProductResponse
	Update(ctx context.Context, update web.ProductUpdate, idUser int) web.ProductResponse
	Delete(ctx context.Context, barangId int, idUser int)
	FindById(ctx context.Context, barangId int, idUser int) web.ProductResponse
	FindAll(ctx context.Context, idUser int) []web.ProductResponse
}

type UserService interface {
	Create(ctx context.Context, request web.PenggunaCreateRequest) web.UserResponse
	Update(ctx context.Context, update web.PenggunaUpdate) web.UserResponse
	FindById(ctx context.Context, penggunaId int) web.UserResponse
	FindByUserLogin(ctx context.Context, NamaPengguna string) web.UserResponse
	LoginAuth(ctx context.Context, request web.LoginRequest) web.LoginResponse
	FindAll(ctx context.Context) []web.UserResponse
}

type TransaksiService interface {
	Create(ctx context.Context, request web.TransactionCreateRequest, idUser int) web.TransaksiResponse
	ReportAll(ctx context.Context, idUser int) []web.TransaksiResponse
}
