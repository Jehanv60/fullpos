package service

import (
	"context"

	"github.com/Jehanv60/model/domain"
	"github.com/Jehanv60/model/web"
)

type ProductService interface {
	Create(ctx context.Context, request web.ProductCreateRequest, authContext *domain.Login) (web.ProductResponse, error)
	Update(ctx context.Context, update web.ProductUpdate, idUser int) (web.ProductResponse, error)
	Delete(ctx context.Context, barangId int, idUser int) error
	FindById(ctx context.Context, barangId int, idUser int) (web.ProductResponse, error)
	FindAll(ctx context.Context, idUser int) ([]web.ProductResponse, error)
}

type UserService interface {
	Create(ctx context.Context, request web.PenggunaCreateRequest) (web.UserResponse, error)
	Update(ctx context.Context, update web.PenggunaUpdate) (web.UserResponse, error)
	FindById(ctx context.Context, penggunaId int) (web.UserResponse, error)
	FindByUserLogin(ctx context.Context, NamaPengguna string) (web.UserResponse, error)
	LoginAuth(ctx context.Context, request web.LoginRequest) (web.LoginResponse, error)
	FindAll(ctx context.Context) ([]web.UserResponse, error)
}

type TransaksiService interface {
	Create(ctx context.Context, request web.TransactionCreateRequest, authContext *domain.Login) (web.TransaksiResponse, error)
	ReportAll(ctx context.Context, idUser int) ([]web.TransaksiResponse, error)
}
