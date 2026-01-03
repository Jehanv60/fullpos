package controller

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/Jehanv60/helper"
	"github.com/Jehanv60/model/web"
	"github.com/Jehanv60/service"
	"github.com/golang-jwt/jwt/v5"
	"github.com/julienschmidt/httprouter"
)

type ProductControllerImpl struct {
	ProductService service.ProductService
	UserService    service.UserService
	jwt            jwt.RegisteredClaims
}

func NewProductController(productService service.ProductService, UserService service.UserService) ProductController {
	return &ProductControllerImpl{
		ProductService: productService,
		UserService:    UserService,
	}
}

func (controller *ProductControllerImpl) Create(w http.ResponseWriter, r *http.Request, params httprouter.Params) {
	// idUser := controller.UserService.FindByUserLogin(r.Context(), util.TokenEnv(r))
	productCreateRequest := web.ProductCreateRequest{}
	helper.ReadFromBody(r, &productCreateRequest)
	rCreate := controller.ProductService.Create(r.Context(), productCreateRequest, 31)
	webResponse := web.WebResponse{
		Code:   200,
		Status: "Ok",
		Data:   rCreate,
	}
	helper.WriteToResponse(w, webResponse)
}

func (controller *ProductControllerImpl) Update(w http.ResponseWriter, r *http.Request, params httprouter.Params) {
	// idUser := controller.UserService.FindByUserLogin(r.Context(), util.TokenEnv(r))
	productUpdate := web.ProductUpdate{}
	helper.ReadFromBody(r, &productUpdate)
	id, err := strconv.Atoi(params.ByName("productId"))
	helper.PanicError(err)
	productUpdate.Id = id
	// barangUpdate.IdUser = idUser.Id
	rUpdate := controller.ProductService.Update(r.Context(), productUpdate, 31)
	webResponse := web.WebResponse{
		Code:   200,
		Status: "Ok",
		Data:   rUpdate,
	}
	helper.WriteToResponse(w, webResponse)
}

func (controller *ProductControllerImpl) Delete(w http.ResponseWriter, r *http.Request, params httprouter.Params) {
	// idUser := controller.UserService.FindByUserLogin(r.Context(), util.TokenEnv(r))
	id, err := strconv.Atoi(params.ByName("productId"))
	helper.PanicError(err)
	controller.ProductService.Delete(r.Context(), id, 31)
	webResponse := web.WebResponse{
		Code:   200,
		Status: "Ok",
	}
	w.Header().Add("Content-Type", "application/json")
	encoder := json.NewEncoder(w)
	err = encoder.Encode(webResponse)
	helper.PanicError(err)
}

func (controller *ProductControllerImpl) FindById(w http.ResponseWriter, r *http.Request, params httprouter.Params) {
	// idUser := controller.UserService.FindByUserLogin(r.Context(), util.TokenEnv(r))
	id, err := strconv.Atoi(params.ByName("productId"))
	helper.PanicError(err)
	rFindById := controller.ProductService.FindById(r.Context(), id, 31)
	webResponse := web.WebResponse{
		Code:   200,
		Status: "Ok",
		Data:   rFindById,
	}
	helper.WriteToResponse(w, webResponse)
}

func (controller *ProductControllerImpl) FindAll(w http.ResponseWriter, r *http.Request, params httprouter.Params) {
	userID := r.Context().Value("id").(int)
	rFindAll := controller.ProductService.FindAll(r.Context(), userID)
	webResponse := web.WebResponse{
		Code:   200,
		Status: "Ok",
		Data:   rFindAll,
	}
	helper.WriteToResponse(w, webResponse)
}
