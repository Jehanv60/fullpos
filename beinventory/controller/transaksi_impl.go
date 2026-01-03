package controller

import (
	"net/http"

	"github.com/Jehanv60/helper"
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

func (controller *TransaksiControllerImpl) Create(w http.ResponseWriter, r *http.Request, params httprouter.Params) {
	// idUser := controller.UserService.FindByUserLogin(r.Context(), util.TokenEnv(r))
	transaksiCreateRequest := web.TransactionCreateRequest{}
	helper.ReadFromBody(r, &transaksiCreateRequest)
	transaksiResponse := controller.TransactionService.Create(r.Context(), transaksiCreateRequest, 31)
	webResponse := web.WebResponse{
		Code:   200,
		Status: "Ok",
		Data:   transaksiResponse,
	}
	helper.WriteToResponse(w, webResponse)
}

func (controller *TransaksiControllerImpl) ReportAll(w http.ResponseWriter, r *http.Request, params httprouter.Params) {
	// idUser := controller.UserService.FindByUserLogin(r.Context(), util.TokenEnv(r))
	transaksiResponse := controller.TransactionService.ReportAll(r.Context(), 31)
	webResponse := web.WebResponse{
		Code:   200,
		Status: "Ok",
		Data:   transaksiResponse,
	}
	helper.WriteToResponse(w, webResponse)
}
