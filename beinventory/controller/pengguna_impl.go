package controller

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/Jehanv60/exception"
	"github.com/Jehanv60/helper"
	"github.com/Jehanv60/model/web"
	"github.com/Jehanv60/service"
	"github.com/go-playground/validator/v10"
	"github.com/julienschmidt/httprouter"
)

type UserControllerImpl struct {
	UserService service.UserService
	Validate    *validator.Validate
}

func NewPenggunaController(UserService service.UserService, validate *validator.Validate) PenggunaController {
	return &UserControllerImpl{
		UserService: UserService,
		Validate:    validate,
	}
}

// Helper untuk merender error secara konsisten
func (controller *UserControllerImpl) renderErrorResponse(w http.ResponseWriter, err error) {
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

	var sameFoundErr exception.SameFound
	if errors.As(err, &sameFoundErr) {
		w.WriteHeader(http.StatusConflict)
		helper.WriteToResponse(w, web.WebResponse{
			Code:   http.StatusConflict,
			Status: "Conflict",
			Data:   sameFoundErr.Message,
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

// Create implements PenggunaController.
func (controller *UserControllerImpl) Create(w http.ResponseWriter, r *http.Request, params httprouter.Params) {
	penggunaCreateRequest := web.PenggunaCreateRequest{}
	helper.ReadFromBody(r, &penggunaCreateRequest)

	rCreate, err := controller.UserService.Create(r.Context(), penggunaCreateRequest)
	if err != nil {
		controller.renderErrorResponse(w, err)
		return
	}

	webResponse := web.WebResponse{
		Code:   http.StatusCreated,
		Status: "Ok",
		Data:   rCreate,
	}
	helper.WriteToResponse(w, webResponse)
}

// FindAll implements PenggunaController.
func (controller *UserControllerImpl) FindAll(w http.ResponseWriter, r *http.Request, params httprouter.Params) {
	penggunaResponse, err := controller.UserService.FindAll(r.Context())
	if err != nil {
		controller.renderErrorResponse(w, err)
		return
	}

	webResponse := web.WebResponse{
		Code:   200,
		Status: "Ok",
		Data:   penggunaResponse,
	}
	helper.WriteToResponse(w, webResponse)
}

// FindById implements PenggunaController.
func (controller *UserControllerImpl) FindById(w http.ResponseWriter, r *http.Request, params httprouter.Params) {
	id, err := strconv.Atoi(params.ByName("penggunaId"))
	if err != nil {
		controller.renderErrorResponse(w, errors.New("invalid user ID"))
		return
	}

	penggunaResponse, err := controller.UserService.FindById(r.Context(), id)
	if err != nil {
		controller.renderErrorResponse(w, err)
		return
	}

	webResponse := web.WebResponse{
		Code:   200,
		Status: "Ok",
		Data:   penggunaResponse,
	}
	helper.WriteToResponse(w, webResponse)
}

// Update implements PenggunaController.
func (controller *UserControllerImpl) Update(w http.ResponseWriter, r *http.Request, params httprouter.Params) {
	penggunaUpdate := web.PenggunaUpdate{}
	helper.ReadFromBody(r, &penggunaUpdate)
	id, err := strconv.Atoi(params.ByName("penggunaId"))
	if err != nil {
		controller.renderErrorResponse(w, errors.New("invalid user ID"))
		return
	}
	penggunaUpdate.Id = id

	rUpdate, err := controller.UserService.Update(r.Context(), penggunaUpdate)
	if err != nil {
		controller.renderErrorResponse(w, err)
		return
	}

	webResponse := web.WebResponse{
		Code:   200,
		Status: "Ok",
		Data:   rUpdate,
	}
	helper.WriteToResponse(w, webResponse)
}
