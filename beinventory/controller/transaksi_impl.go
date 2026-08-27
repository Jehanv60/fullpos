package controller

import (
	"errors"
	"net/http"

	"github.com/Jehanv60/exception"
	"github.com/Jehanv60/helper"
	"github.com/Jehanv60/middleware"
	"github.com/Jehanv60/model/domain"
	"github.com/Jehanv60/model/web"
	"github.com/Jehanv60/service"
	"github.com/julienschmidt/httprouter"
)

type TransaksiControllerImpl struct {
	TransactionService service.TransaksiService
	UserService        service.UserService
	ProductService     service.ProductService
}

func NewTransaksiController(transaksiService service.TransaksiService, UserService service.UserService, productService service.ProductService) TransaksiController {
	return &TransaksiControllerImpl{
		TransactionService: transaksiService,
		UserService:        UserService,
		ProductService:     productService,
	}
}

// Helper untuk merender error secara konsisten
func (controller *TransaksiControllerImpl) renderErrorResponse(w http.ResponseWriter, err error) {
	w.Header().Set("Content-Type", "application/json")

	var validationErr *exception.ErrorResponse
	if errors.As(err, &validationErr) {
		w.WriteHeader(http.StatusBadRequest)
		helper.WriteToResponse(w, web.WebResponse{
			Code:   http.StatusBadRequest,
			Status: "Validation Error",
			Data:   validationErr.Errors,
		})
		return
	}

	var notFoundErr exception.NotFound
	if errors.As(err, &notFoundErr) {
		w.WriteHeader(http.StatusNotFound)
		helper.WriteToResponse(w, web.WebResponse{
			Code:   http.StatusNotFound,
			Status: "Not Found",
			Data:   notFoundErr.Message,
		})
		return
	}

	var notEqualErr exception.NotEqual
	if errors.As(err, &notEqualErr) {
		w.WriteHeader(http.StatusBadRequest)
		helper.WriteToResponse(w, web.WebResponse{
			Code:   http.StatusBadRequest,
			Status: "Bad Request",
			Data:   notEqualErr.Message,
		})
		return
	}

	w.WriteHeader(http.StatusInternalServerError)
	helper.WriteToResponse(w, web.WebResponse{
		Code:   http.StatusInternalServerError,
		Status: "Internal Server Error",
		Data:   err.Error(),
	})
}

func (controller *TransaksiControllerImpl) Create(w http.ResponseWriter, r *http.Request, params httprouter.Params) {
	transaksiCreateRequest := web.TransactionCreateRequest{}
	helper.ReadFromBody(r, &transaksiCreateRequest)

	ctx := r.Context()
	rValue, ok := ctx.Value(middleware.ContextAuthUserKey).(*domain.Login)
	if !ok || rValue == nil {
		controller.renderErrorResponse(w, errors.New("unauthorized"))
		return
	}

	transaksiResponse, err := controller.TransactionService.Create(r.Context(), transaksiCreateRequest, rValue)
	if err != nil {
		controller.renderErrorResponse(w, err)
		return
	}

	webResponse := web.WebResponse{
		Code:   http.StatusOK,
		Status: "Ok",
		Data:   transaksiResponse,
	}
	helper.WriteToResponse(w, webResponse)
}

func (controller *TransaksiControllerImpl) ReportAll(w http.ResponseWriter, r *http.Request, params httprouter.Params) {
	// Gunakan ID user asli dari middleware, jangan hardcoded 31
	ctx := r.Context()
	rValue, _ := ctx.Value(middleware.ContextAuthUserKey).(*domain.Login)

	transaksiResponse, _ := controller.TransactionService.ReportAll(r.Context(), rValue.Id)

	webResponse := web.WebResponse{
		Code:   http.StatusOK,
		Status: "Ok",
		Data:   transaksiResponse,
	}
	helper.WriteToResponse(w, webResponse)
}
