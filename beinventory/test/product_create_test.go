package test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Jehanv60/controller"
	"github.com/Jehanv60/middleware"
	"github.com/Jehanv60/model/domain"
	"github.com/Jehanv60/model/web"
	"github.com/Jehanv60/repository"
	"github.com/Jehanv60/service"
	"github.com/go-playground/validator/v10"
	"github.com/julienschmidt/httprouter"
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/assert"
)

func setupProductTest(t *testing.T) (*service.ProductServiceImpl, sqlmock.Sqlmock, *controller.ProductControllerImpl) {
	db, mock, err := sqlmock.New()
	assert.NoError(t, err)

	validate := validator.New()
	logger := logrus.New()
	repo := repository.NewRepositoryProduct()

	productService := service.NewProductService(repo, db, validate, logger)
	// Kita cast ke implementasi aslinya untuk kebutuhan internal test jika perlu
	serviceImpl := productService.(*service.ProductServiceImpl)

	// Mocking UserService karena ProductController membutuhkannya
	productController := controller.NewProductController(productService, nil)
	controllerImpl := productController.(*controller.ProductControllerImpl)

	return serviceImpl, mock, controllerImpl
}

func TestCreateProduct_Success(t *testing.T) {
	serviceImpl, mock, controllerImpl := setupProductTest(t)
	_ = serviceImpl

	authContext := &domain.Login{Id: 1, Username: "admin"}
	requestBody := web.ProductCreateRequest{
		CodeProd:     "BRG-001",
		NameProd:     "Produk Test",
		Price:        1000,
		SellingPrice: 2000,
		Stock:        10,
		Note:         "Test Note",
	}

	// 1. Mock Transaction Begin
	mock.ExpectBegin()

	// 2. Mock FindByNameRegister (Cek duplikasi - return empty)
	rows := sqlmock.NewRows([]string{"code_prod"})
	mock.ExpectQuery("select code_prod from product").
		WithArgs(requestBody.CodeProd, authContext.Id).
		WillReturnRows(rows)

	// 3. Mock Save
	mock.ExpectQuery("insert into product").
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))

	// 4. Mock Transaction Commit
	mock.ExpectCommit()

	body, _ := json.Marshal(requestBody)
	req := httptest.NewRequest(http.MethodPost, "/api/products", bytes.NewBuffer(body))
	// Inject Auth Context
	ctx := context.WithValue(req.Context(), middleware.ContextAuthUserKey, authContext)
	req = req.WithContext(ctx)

	recorder := httptest.NewRecorder()
	controllerImpl.Create(recorder, req, httprouter.Params{})

	assert.Equal(t, http.StatusCreated, recorder.Code)

	var response web.WebResponse
	json.Unmarshal(recorder.Body.Bytes(), &response)
	assert.Equal(t, "Ok", response.Status)
}

func TestCreateProduct_Failed_DuplicateCode(t *testing.T) {
	serviceImpl, mock, controllerImpl := setupProductTest(t)
	_ = serviceImpl

	authContext := &domain.Login{Id: 1, Username: "admin"}
	requestBody := web.ProductCreateRequest{
		CodeProd: "BRG-001",
		NameProd: "Produk Duplikat",
	}

	mock.ExpectBegin()
	// Mock FindByNameRegister menemukan data yang sama
	rows := sqlmock.NewRows([]string{"code_prod"}).AddRow("BRG-001")
	mock.ExpectQuery("select code_prod from product").
		WithArgs(requestBody.CodeProd, authContext.Id).
		WillReturnRows(rows)

	mock.ExpectRollback()

	body, _ := json.Marshal(requestBody)
	req := httptest.NewRequest(http.MethodPost, "/api/products", bytes.NewBuffer(body))
	ctx := context.WithValue(req.Context(), middleware.ContextAuthUserKey, authContext)
	req = req.WithContext(ctx)

	recorder := httptest.NewRecorder()
	controllerImpl.Create(recorder, req, httprouter.Params{})

	assert.Equal(t, http.StatusConflict, recorder.Code)

	var response web.WebResponse
	json.Unmarshal(recorder.Body.Bytes(), &response)
	assert.Equal(t, "Conflict", response.Status)
	assert.Contains(t, response.Data.(string), "Sudah Digunakan")
}

func TestCreateProduct_Failed_Validation(t *testing.T) {
	_, _, controllerImpl := setupProductTest(t)

	authContext := &domain.Login{Id: 1, Username: "admin"}
	// Request dengan field kosong yang required
	requestBody := web.ProductCreateRequest{
		CodeProd: "",
		NameProd: "",
	}

	body, _ := json.Marshal(requestBody)
	req := httptest.NewRequest(http.MethodPost, "/api/products", bytes.NewBuffer(body))
	ctx := context.WithValue(req.Context(), middleware.ContextAuthUserKey, authContext)
	req = req.WithContext(ctx)

	recorder := httptest.NewRecorder()
	controllerImpl.Create(recorder, req, httprouter.Params{})

	assert.Equal(t, http.StatusBadRequest, recorder.Code)

	var response web.WebResponse
	json.Unmarshal(recorder.Body.Bytes(), &response)
	assert.Equal(t, "Validation Error", response.Status)
}

func TestCreateProduct_Failed_PriceInvalid(t *testing.T) {
	serviceImpl, mock, controllerImpl := setupProductTest(t)
	_ = serviceImpl

	authContext := &domain.Login{Id: 1, Username: "admin"}
	requestBody := web.ProductCreateRequest{
		CodeProd:     "BRG-002",
		NameProd:     "Produk Rugi",
		Price:        5000,
		SellingPrice: 4000, // Harga jual < harga beli
		Stock:        10,
	}

	mock.ExpectBegin()
	// Cek duplikasi aman
	mock.ExpectQuery("select code_prod from product").
		WillReturnRows(sqlmock.NewRows([]string{"code_prod"}))

	mock.ExpectRollback()

	body, _ := json.Marshal(requestBody)
	req := httptest.NewRequest(http.MethodPost, "/api/products", bytes.NewBuffer(body))
	ctx := context.WithValue(req.Context(), middleware.ContextAuthUserKey, authContext)
	req = req.WithContext(ctx)

	recorder := httptest.NewRecorder()
	controllerImpl.Create(recorder, req, httprouter.Params{})

	assert.Equal(t, http.StatusBadRequest, recorder.Code)

	var response web.WebResponse
	json.Unmarshal(recorder.Body.Bytes(), &response)
	assert.Equal(t, "Bad Request", response.Status)
	assert.Contains(t, response.Data.(string), "Tidak Boleh Dibawah Harga Beli")
}
