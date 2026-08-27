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
	"github.com/sirupsen/logrus"
)

type ProductServiceImpl struct {
	ProductRepository repository.ProductRepository
	DB                *sql.DB
	Validate          *validator.Validate
	Logger            *logrus.Logger
}

func NewProductService(productRepository repository.ProductRepository, DB *sql.DB, validate *validator.Validate, logger *logrus.Logger) ProductService {
	return &ProductServiceImpl{
		ProductRepository: productRepository,
		DB:                DB,
		Validate:          validate,
		Logger:            logger,
	}
}

func (service *ProductServiceImpl) Create(ctx context.Context, request web.ProductCreateRequest, authContext *domain.Login) (web.ProductResponse, error) {
	service.Validate.RegisterValidation("alphanumdash", util.ValidateAlphanumdash)
	err := service.Validate.Struct(request)
	err = util.ValidateRequest(err)
	if err != nil {
		return web.ProductResponse{}, err
	}

	tx, err := service.DB.Begin()
	if err != nil {
		return web.ProductResponse{}, err
	}
	defer helper.CommitOrRollback(tx)

	rFindByNameRegister := service.ProductRepository.FindByNameRegister(ctx, tx, request.CodeProd, authContext)
	if rFindByNameRegister.CodeProd == request.CodeProd {
		return web.ProductResponse{}, exception.NewSameFound(fmt.Sprintf("%s Sudah Digunakan", request.CodeProd))
	}
	products := domain.Product{
		IdUser:       authContext.Id,
		CodeProd:     request.CodeProd,
		NameProd:     request.NameProd,
		Price:        request.Price,
		SellingPrice: request.SellingPrice,
		Note:         request.Note,
		Stock:        request.Stock,
		UserCreated:  authContext.Username,
		CreatedAt:    time.Now().UTC(),
		IsActive:     true,
		DeletedAt:    nil,
	}
	if products.SellingPrice < products.Price {
		return web.ProductResponse{}, exception.NewNotEqual(fmt.Sprintf("Harga Jual Tidak Boleh Dibawah Harga Beli"))
	}
	products.Profit = products.SellingPrice - products.Price
	products, err = service.ProductRepository.Save(ctx, tx, products)
	if err != nil {
		service.Logger.WithFields(
			logrus.Fields{
				"input": products,
				"err":   err,
			}).Info("dari user")
		return web.ProductResponse{}, err
	}
	return helper.ToProductResponse(products), nil
}

func (service *ProductServiceImpl) Update(ctx context.Context, update web.ProductUpdate, idUser int) (web.ProductResponse, error) {
	service.Validate.RegisterValidation("alphanumdash", util.ValidateAlphanumdash)
	err := service.Validate.Struct(update)
	err = util.ValidateRequest(err)
	if err != nil {
		return web.ProductResponse{}, err
	}

	tx, err := service.DB.Begin()
	if err != nil {
		return web.ProductResponse{}, err
	}
	defer helper.CommitOrRollback(tx)

	// 1. Pastikan produk ada berdasarkan ID
	rFindById := service.ProductRepository.FindById(ctx, tx, update.Id, idUser)
	if rFindById.Id != update.Id {
		return web.ProductResponse{}, exception.NewNotFound("Data Barang Tidak Ditemukan")
	}

	// 2. Jika kode barang diubah, cek apakah kode baru sudah dipakai barang lain
	if rFindById.CodeProd != update.CodeProd {
		existing := service.ProductRepository.FindByNameRegister(ctx, tx, update.CodeProd, &domain.Login{Id: idUser})
		if existing.CodeProd != "" {
			return web.ProductResponse{}, exception.NewSameFound(fmt.Sprintf("%s Sudah Digunakan", update.CodeProd))
		}
	}

	rFindById.CodeProd = update.CodeProd
	rFindById.NameProd = update.NameProd
	rFindById.Price = update.Price
	rFindById.SellingPrice = update.SellingPrice
	rFindById.Profit = update.SellingPrice - update.Price
	rFindById.Note = update.Note
	rFindById.Stock = update.Stock

	if rFindById.Profit < 0 {
		return web.ProductResponse{}, exception.NewNotEqual("Harga Jual Tidak Boleh Dibawah Harga Beli")
	}

	rFindById = service.ProductRepository.Update(ctx, tx, rFindById, idUser)
	return helper.ToProductResponse(rFindById), nil
}

func (service *ProductServiceImpl) Delete(ctx context.Context, productId int, idUser int) error {
	tx, err := service.DB.Begin()
	if err != nil {
		return err
	}
	defer helper.CommitOrRollback(tx)

	rFindById := service.ProductRepository.FindById(ctx, tx, productId, idUser)
	if rFindById.Id != productId {
		return exception.NewNotFound("Data Barang Tidak Ditemukan")
	}
	service.ProductRepository.Delete(ctx, tx, rFindById, idUser)
	return nil
}

func (service *ProductServiceImpl) FindById(ctx context.Context, productId int, idUser int) (web.ProductResponse, error) {
	tx, err := service.DB.Begin()
	if err != nil {
		return web.ProductResponse{}, err
	}
	defer helper.CommitOrRollback(tx)

	rFindById := service.ProductRepository.FindById(ctx, tx, productId, idUser)
	if rFindById.Id != productId {
		return web.ProductResponse{}, exception.NewNotFound("Data Barang Tidak Ditemukan")
	}
	return helper.ToProductResponse(rFindById), nil
}

func (service *ProductServiceImpl) FindAll(ctx context.Context, idUser int) ([]web.ProductResponse, error) {
	tx, err := service.DB.Begin()
	if err != nil {
		return nil, err
	}
	defer helper.CommitOrRollback(tx)

	rFindAll := service.ProductRepository.FindAll(ctx, tx, idUser)
	return helper.ToProductsResponse(rFindAll), nil
}
