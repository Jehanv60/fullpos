package test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Jehanv60/middleware"
	"github.com/Jehanv60/model/domain"
	"github.com/Jehanv60/model/web"
	"github.com/julienschmidt/httprouter"
)

func BenchmarkProductService_Create(b *testing.B) {
	// Setup dependencies (dummy testing.T untuk inisialisasi)
	serviceImpl, mock, _ := setupProductTest(&testing.T{})

	authContext := &domain.Login{Id: 1, Username: "admin"}
	request := web.ProductCreateRequest{
		CodeProd:     "BENCH-001",
		NameProd:     "Product Benchmark",
		Price:        1000,
		SellingPrice: 2000,
		Stock:        100,
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		// Mocking database expectation di setiap iterasi
		mock.ExpectBegin()
		mock.ExpectQuery("select code_prod from product").
			WithArgs(request.CodeProd, authContext.Id).
			WillReturnRows(sqlmock.NewRows([]string{"code_prod"}))
		mock.ExpectQuery("insert into product").
			WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))
		mock.ExpectCommit()

		_, _ = serviceImpl.Create(context.Background(), request, authContext)
	}
}

func BenchmarkProductController_Create(b *testing.B) {
	_, mock, controllerImpl := setupProductTest(&testing.T{})

	authContext := &domain.Login{Id: 1, Username: "admin"}
	requestBody := web.ProductCreateRequest{
		CodeProd:     "BENCH-002",
		NameProd:     "Product Controller Bench",
		Price:        5000,
		SellingPrice: 7000,
		Stock:        50,
	}
	body, _ := json.Marshal(requestBody)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		// Mocking database expectation
		mock.ExpectBegin()
		mock.ExpectQuery("select code_prod from product").
			WithArgs(requestBody.CodeProd, authContext.Id).
			WillReturnRows(sqlmock.NewRows([]string{"code_prod"}))
		mock.ExpectQuery("insert into product").
			WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))
		mock.ExpectCommit()

		// Simulasi HTTP Request
		req := httptest.NewRequest(http.MethodPost, "/api/products", bytes.NewReader(body))
		ctx := context.WithValue(req.Context(), middleware.ContextAuthUserKey, authContext)
		req = req.WithContext(ctx)
		recorder := httptest.NewRecorder()

		controllerImpl.Create(recorder, req, httprouter.Params{})
	}
}
