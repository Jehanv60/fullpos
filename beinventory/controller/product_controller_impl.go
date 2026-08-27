package controller

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/Jehanv60/exception"
	"github.com/Jehanv60/helper"
	"github.com/Jehanv60/middleware"
	"github.com/Jehanv60/model/domain"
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

// Helper function dalam controller untuk merender error secara konsisten
func (controller *ProductControllerImpl) renderErrorResponse(w http.ResponseWriter, err error) {
	w.Header().Set("Content-Type", "application/json")

	var validationErr *exception.ErrorResponse // Untuk error validasi umum dari util.ValidateRequest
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

	var sameFoundErr exception.SameFound
	if errors.As(err, &sameFoundErr) {
		w.WriteHeader(http.StatusConflict) // 409 Conflict lebih tepat untuk "sudah ada"
		helper.WriteToResponse(w, web.WebResponse{
			Code:   http.StatusConflict,
			Status: "Conflict",
			Data:   sameFoundErr.Message,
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

	// Default untuk error lain yang tidak terduga
	w.WriteHeader(http.StatusInternalServerError)
	helper.WriteToResponse(w, web.WebResponse{
		Code:   http.StatusInternalServerError,
		Status: "Internal Server Error",
		Data:   err.Error(), // Mengembalikan pesan error
	})
}

// Helper untuk mendapatkan konteks autentikasi
func (controller *ProductControllerImpl) getAuthContext(r *http.Request) (*domain.Login, error) {
	ctx := r.Context()
	authContext, ok := ctx.Value(middleware.ContextAuthUserKey).(*domain.Login)
	if !ok || authContext == nil {
		return nil, errors.New("authentication context missing or invalid")
	}
	return authContext, nil
}

func (controller *ProductControllerImpl) Create(w http.ResponseWriter, r *http.Request, params httprouter.Params) {
	productCreateRequest := web.ProductCreateRequest{}
	helper.ReadFromBody(r, &productCreateRequest)

	authContext, err := controller.getAuthContext(r)
	if err != nil {
		webResponse := web.WebResponse{
			Code:   401,
			Status: "Unauthorized",
			Data:   err.Error(),
		}
		helper.WriteToResponse(w, webResponse)
		return
	}

	rCreate, err := controller.ProductService.Create(r.Context(), productCreateRequest, authContext)
	if err != nil {
		controller.renderErrorResponse(w, err)
		return
	}

	webResponse := web.WebResponse{
		Code:   http.StatusCreated, // Gunakan 201 untuk pembuatan resource yang berhasil
		Status: "Ok",
		Data:   rCreate,
	}
	helper.WriteToResponse(w, webResponse)
}

func (controller *ProductControllerImpl) Update(w http.ResponseWriter, r *http.Request, params httprouter.Params) {
	productUpdate := web.ProductUpdate{}
	helper.ReadFromBody(r, &productUpdate)

	id, err := strconv.Atoi(params.ByName("productId"))
	if err != nil {
		controller.renderErrorResponse(w, errors.New("invalid product ID"))
		return
	}
	productUpdate.Id = id

	authContext, err := controller.getAuthContext(r)
	if err != nil {
		helper.WriteToResponse(w, web.WebResponse{
			Code:   http.StatusUnauthorized,
			Status: "Unauthorized",
			Data:   err.Error(),
		})
		return
	}

	rUpdate, err := controller.ProductService.Update(r.Context(), productUpdate, authContext.Id)
	if err != nil {
		controller.renderErrorResponse(w, err)
		return
	}

	webResponse := web.WebResponse{
		Code:   http.StatusOK,
		Status: "Ok",
		Data:   rUpdate,
	}
	helper.WriteToResponse(w, webResponse)
}

func (controller *ProductControllerImpl) Delete(w http.ResponseWriter, r *http.Request, params httprouter.Params) {
	id, err := strconv.Atoi(params.ByName("productId"))
	if err != nil {
		controller.renderErrorResponse(w, errors.New("invalid product ID"))
		return
	}

	authContext, err := controller.getAuthContext(r)
	if err != nil {
		helper.WriteToResponse(w, web.WebResponse{
			Code:   http.StatusUnauthorized,
			Status: "Unauthorized",
			Data:   err.Error(),
		})
		return
	}

	err = controller.ProductService.Delete(r.Context(), id, authContext.Id)
	if err != nil {
		controller.renderErrorResponse(w, err)
		return
	}

	webResponse := web.WebResponse{
		Code:   http.StatusOK,
		Status: "Ok",
		Data:   "Product deleted successfully",
	}
	helper.WriteToResponse(w, webResponse)
}

func (controller *ProductControllerImpl) FindById(w http.ResponseWriter, r *http.Request, params httprouter.Params) {
	id, err := strconv.Atoi(params.ByName("productId"))
	if err != nil {
		controller.renderErrorResponse(w, errors.New("invalid product ID"))
		return
	}

	authContext, err := controller.getAuthContext(r)
	if err != nil {
		helper.WriteToResponse(w, web.WebResponse{
			Code:   http.StatusUnauthorized,
			Status: "Unauthorized",
			Data:   err.Error(),
		})
		return
	}

	rFindById, err := controller.ProductService.FindById(r.Context(), id, authContext.Id)
	if err != nil {
		controller.renderErrorResponse(w, err)
		return
	}

	webResponse := web.WebResponse{
		Code:   http.StatusOK,
		Status: "Ok",
		Data:   rFindById,
	}
	helper.WriteToResponse(w, webResponse)
}

func (controller *ProductControllerImpl) FindAll(w http.ResponseWriter, r *http.Request, params httprouter.Params) {
	authContext, err := controller.getAuthContext(r)
	if err != nil {
		helper.WriteToResponse(w, web.WebResponse{
			Code:   http.StatusUnauthorized,
			Status: "Unauthorized",
			Data:   err.Error(),
		})
		return
	}

	rFindAll, err := controller.ProductService.FindAll(r.Context(), authContext.Id)
	if err != nil {
		controller.renderErrorResponse(w, err)
		return
	}

	webResponse := web.WebResponse{
		Code:   http.StatusOK,
		Status: "Ok",
		Data:   rFindAll,
	}
	helper.WriteToResponse(w, webResponse)
}
