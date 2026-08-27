package service

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/Jehanv60/exception"
	"github.com/Jehanv60/helper"
	"github.com/Jehanv60/model/domain"
	"github.com/Jehanv60/model/web"
	"github.com/Jehanv60/repository"
	"github.com/Jehanv60/util"
	"github.com/go-playground/validator/v10"
	"github.com/golang-jwt/jwt/v5"
)

type UserServiceImpl struct {
	PenggunaRepository repository.PenggunaRepository
	DB                 *sql.DB
	Validate           *validator.Validate
}

func NewUserService(penggunaRepository repository.PenggunaRepository, DB *sql.DB, validate *validator.Validate) UserService {
	return &UserServiceImpl{
		PenggunaRepository: penggunaRepository,
		DB:                 DB,
		Validate:           validate,
	}
}

// Create implements UserService.
func (service *UserServiceImpl) Create(ctx context.Context, request web.PenggunaCreateRequest) (web.UserResponse, error) {
	err := service.Validate.Struct(request)
	err = util.ValidateRequest(err)
	if err != nil {
		return web.UserResponse{}, err
	}

	tx, err := service.DB.Begin()
	if err != nil {
		return web.UserResponse{}, err
	}
	defer helper.CommitOrRollback(tx)

	penggunass := service.PenggunaRepository.FindByPenggunaRegister(ctx, tx, request.Pengguna, request.Email)
	if penggunass.Pengguna == request.Pengguna {
		return web.UserResponse{}, exception.NewSameFound(fmt.Sprintf("%s Sudah Digunakan", request.Pengguna))
	}
	if penggunass.Email == request.Email {
		return web.UserResponse{}, exception.NewSameFound(fmt.Sprintf("%s Sudah Digunakan", request.Email))
	}

	penggunas := domain.Pengguna{
		Pengguna: request.Pengguna,
		Email:    request.Email,
		Sandi:    request.Sandi,
	}
	hashedPass, err := util.Hashpassword(penggunas.Sandi)
	if err != nil {
		return web.UserResponse{}, err
	}

	penggunas.Sandi = hashedPass
	penggunas = service.PenggunaRepository.Save(ctx, tx, penggunas)
	return helper.ToPenggunaResponse(penggunas), nil
}

// FindAll implements UserService.
func (service *UserServiceImpl) FindAll(ctx context.Context) ([]web.UserResponse, error) {
	tx, err := service.DB.Begin()
	if err != nil {
		return nil, err
	}
	defer helper.CommitOrRollback(tx)

	penggunas := service.PenggunaRepository.FindAll(ctx, tx)
	return helper.ToPenggunaResponses(penggunas), nil
}

// FindById implements UserService.
func (service *UserServiceImpl) FindById(ctx context.Context, penggunaId int) (web.UserResponse, error) {
	tx, err := service.DB.Begin()
	if err != nil {
		return web.UserResponse{}, err
	}
	defer helper.CommitOrRollback(tx)

	penggunas := service.PenggunaRepository.FindById(ctx, tx, penggunaId)
	if penggunas.Id != penggunaId {
		return web.UserResponse{}, exception.NewNotFound("Data Tidak Ditemukan")
	}
	return helper.ToPenggunaResponse(penggunas), nil
}

// FindByUserLogin implements UserService.
func (service *UserServiceImpl) FindByUserLogin(ctx context.Context, namaPengguna string) (web.UserResponse, error) {
	tx, err := service.DB.Begin()
	if err != nil {
		return web.UserResponse{}, err
	}
	defer helper.CommitOrRollback(tx)

	penggunas := service.PenggunaRepository.FindByPenggunaLogin(ctx, tx, namaPengguna)
	return helper.ToPenggunaResponse(penggunas), nil
}

// Update implements UserService.
func (service *UserServiceImpl) Update(ctx context.Context, update web.PenggunaUpdate) (web.UserResponse, error) {
	service.Validate.RegisterValidation("alphanumdash", util.ValidateAlphanumdash)
	err := service.Validate.Struct(update)
	err = util.ValidateRequest(err)
	if err != nil {
		return web.UserResponse{}, err
	}

	tx, err := service.DB.Begin()
	if err != nil {
		return web.UserResponse{}, err
	}
	defer helper.CommitOrRollback(tx)

	penggunas := service.PenggunaRepository.FindById(ctx, tx, update.Id)
	if penggunas.Id != update.Id {
		return web.UserResponse{}, exception.NewNotFound("Data Tidak Ditemukan")
	}

	// Cek apakah username atau email baru sudah digunakan oleh user lain
	existing := service.PenggunaRepository.FindByPenggunaRegister(ctx, tx, update.Pengguna, update.Email)
	if existing.Id != 0 && existing.Id != update.Id {
		if existing.Pengguna == update.Pengguna {
			return web.UserResponse{}, exception.NewSameFound(fmt.Sprintf("%s Sudah Digunakan", update.Pengguna))
		}
		if existing.Email == update.Email {
			return web.UserResponse{}, exception.NewSameFound(fmt.Sprintf("%s Sudah Digunakan", update.Email))
		}
	}

	penggunas.Pengguna = update.Pengguna
	penggunas.Email = update.Email

	if update.Sandi != "" {
		hashedPass, err := util.Hashpassword(update.Sandi)
		if err != nil {
			return web.UserResponse{}, err
		}
		penggunas.Sandi = hashedPass
	}

	penggunas = service.PenggunaRepository.Update(ctx, tx, penggunas)
	return helper.ToPenggunaResponse(penggunas), nil
}

func (service *UserServiceImpl) LoginAuth(ctx context.Context, request web.LoginRequest) (web.LoginResponse, error) {
	// service.Validate.RegisterValidation("alphanumdash", util.ValidateAlphanumdash)
	err := service.Validate.Struct(request)
	err = util.ValidateRequest(err)
	if err != nil {
		return web.LoginResponse{}, err
	}

	tx, err := service.DB.Begin()
	if err != nil {
		return web.LoginResponse{}, err
	}
	defer helper.CommitOrRollback(tx)

	userData := service.PenggunaRepository.LoginAuth(ctx, tx, request.UserOrEmail)
	if userData.Id == 0 {
		return web.LoginResponse{}, exception.NewNotFound("Username atau Email tidak ditemukan")
	}

	isvalid := util.Unhashpassword(request.Password, userData.Password)
	if !isvalid {
		return web.LoginResponse{}, exception.NewNotFound("Username Atau Email Dan Password Tidak Sesuai")
	}

	claims := jwt.MapClaims{}
	claims["Username"] = userData.Username
	claims["id"] = userData.Id
	claims["exp"] = time.Now().Add(time.Hour * 1).Unix()

	token, err := util.GenerateToken(&claims)
	if err != nil {
		return web.LoginResponse{}, err
	}

	return helper.ToLoginResponse(token), nil
}
