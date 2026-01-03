package service

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/Jehanv60/exception"
	"github.com/Jehanv60/helper"
	"github.com/Jehanv60/model/domain"
	"github.com/Jehanv60/model/web"
	"github.com/Jehanv60/repository"
	"github.com/Jehanv60/util"
	"github.com/go-playground/validator/v10"
)

type ProductServiceImpl struct {
	ProductRepository repository.ProductRepository
	DB                *sql.DB
	Validate          *validator.Validate
}

func NewProductService(productRepository repository.ProductRepository, DB *sql.DB, validate *validator.Validate) ProductService {
	return &ProductServiceImpl{
		ProductRepository: productRepository,
		DB:                DB,
		Validate:          validate,
	}
}

func (service *ProductServiceImpl) Create(ctx context.Context, request web.ProductCreateRequest, idUser int) web.ProductResponse {
	service.Validate.RegisterValidation("alphanumdash", util.ValidateAlphanumdash)
	err := service.Validate.Struct(request)
	util.ErrValidateSelf(err)
	tx, err := service.DB.Begin()
	helper.PanicError(err)
	defer helper.CommitOrRollback(tx)
	rFindByNameRegister := service.ProductRepository.FindByNameRegister(ctx, tx, request.CodeProd, idUser)
	if rFindByNameRegister.CodeProd == request.CodeProd {
		panic(exception.NewSameFound(fmt.Sprintf("%s Sudah Digunakan, Mohon Untuk Cek Di Inventory", request.CodeProd)))
	}
	// if barang.NameProd == request.NameProd {
	// 	panic(exception.NewSameFound(fmt.Sprintf("%s Sudah Digunakan, Mohon Untuk Cek Di Inventory", request.NameProd)))
	// }
	products := domain.Product{
		IdUser:       idUser,
		CodeProd:     request.CodeProd,
		NameProd:     request.NameProd,
		Price:        request.Price,
		SellingPrice: request.SellingPrice,
		Profit:       request.SellingPrice - request.Price,
		Note:         request.Note,
		Stock:        request.Stock,
	}
	//validasi sudah menggunakan validate
	//Validasi jika input dirubah dari inspect elemen
	// if products.Profit < 0 {
	// 	panic(exception.NewNotEqual("Harga Profit Tidak Boleh Dibawah Harga Jual"))
	// }
	products = service.ProductRepository.Save(ctx, tx, products, idUser)
	return helper.ToProductResponse(products)
}

func (service *ProductServiceImpl) Update(ctx context.Context, update web.ProductUpdate, idUser int) web.ProductResponse {
	service.Validate.RegisterValidation("alphanumdash", util.ValidateAlphanumdash)
	err := service.Validate.Struct(update)
	util.ErrValidateSelf(err)
	tx, err := service.DB.Begin()
	helper.PanicError(err)
	defer helper.CommitOrRollback(tx)
	rFindById := service.ProductRepository.FindByIdCode(ctx, tx, update.CodeProd, update.Id, idUser)
	if rFindById.Id != update.Id {
		panic(exception.NewNotFound("Data Barang Tidak Ditemukan"))
	}
	if rFindById.CodeProd == update.CodeProd {
		panic(exception.NewSameFound(fmt.Sprintf("%s Sudah Digunakan, Mohon Untuk Cek Di Inventory", update.CodeProd)))
	}
	rFindById.CodeProd = update.CodeProd
	rFindById.NameProd = update.NameProd
	rFindById.Price = update.Price
	rFindById.SellingPrice = update.SellingPrice
	rFindById.Profit = update.SellingPrice - update.Price
	rFindById.Note = update.Note
	rFindById.Stock = update.Stock
	if rFindById.Profit < 0 {
		panic(exception.NewNotEqual("Harga Profit Tidak Boleh Dibawah Harga Jual"))
	}
	rFindById = service.ProductRepository.Update(ctx, tx, rFindById, idUser)
	return helper.ToProductResponse(rFindById)
	//before tuning
	// rFindByNameUpdate := service.ProductRepository.FindByNameUpdate(ctx, tx, rFindById.CodeProd, rFindById.NameProd, idUser)
	// if rFindById.Id == rFindByNameUpdate.Id {
	// 	if rFindById.Profit < 0 {
	// 		panic(exception.NewNotEqual("Harga Profit Tidak Boleh Dibawah Harga Jual"))
	// 	}
	// 	rFindById = service.ProductRepository.Update(ctx, tx, rFindById, idUser)
	// 	return helper.ToProductResponse(rFindById)
	// }
	// if rFindById.Id != rFindByNameUpdate.Id {
	// 	if rFindById.CodeProd == rFindByNameUpdate.CodeProd {
	// 		panic(exception.NewSameFound(fmt.Sprintf("%s Sudah Digunakan, Mohon Untuk Cek Di Inventory", update.CodeProd)))
	// 	}
	// 	// if rFindById.NameProd == rFindByNameUpdate.NameProd {
	// 	// 	panic(exception.NewSameFound(fmt.Sprintf("%s Sudah Digunakan, Mohon Untuk Cek Di Inventory", update.NameProd)))
	// 	// }
	// }
	// if rFindById.Profit < 0 {
	// 	panic(exception.NewNotEqual("Harga Profit Tidak Boleh Dibawah Harga Jual"))
	// }

}

func (service *ProductServiceImpl) Delete(ctx context.Context, productId int, idUser int) {
	tx, err := service.DB.Begin()
	helper.PanicError(err)
	defer helper.CommitOrRollback(tx)
	rFindById := service.ProductRepository.FindById(ctx, tx, productId, idUser)
	if rFindById.Id != productId {
		panic(exception.NewNotFound("Data Barang Tidak Ditemukan"))
	}
	service.ProductRepository.Delete(ctx, tx, rFindById, idUser)
}

func (service *ProductServiceImpl) FindById(ctx context.Context, productId int, idUser int) web.ProductResponse {
	tx, err := service.DB.Begin()
	helper.PanicError(err)
	defer helper.CommitOrRollback(tx)
	rFindById := service.ProductRepository.FindById(ctx, tx, productId, idUser)
	if rFindById.Id != productId {
		panic(exception.NewNotFound("Data Barang Tidak Ditemukan"))
	}
	return helper.ToProductResponse(rFindById)
}

func (service *ProductServiceImpl) FindAll(ctx context.Context, idUser int) []web.ProductResponse {
	tx, err := service.DB.Begin()
	helper.PanicError(err)
	defer helper.CommitOrRollback(tx)
	rFindAll := service.ProductRepository.FindAll(ctx, tx, idUser)
	return helper.ToProductsResponse(rFindAll)
}
