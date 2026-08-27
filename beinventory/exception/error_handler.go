package exception

import (
	"net/http"

	"github.com/Jehanv60/helper"
	"github.com/Jehanv60/model/web"
)

func ErrorHandler(w http.ResponseWriter, r *http.Request, err interface{}) {
	switch e := err.(type) {
	case NotFound:
		renderError(w, http.StatusNotFound, "Not Found", e.Message)
		return
	case NotEqual:
		renderError(w, http.StatusBadRequest, "Bad Request", e.Message)
		return
	case SameFound:
		renderError(w, http.StatusConflict, "Conflict", e.Message)
		return
	case ValidateFound:
		validationErrorResponse(w, e)
		return
	case *ErrorResponse:
		renderError(w, http.StatusBadRequest, "Validation Error", e.Errors)
		return
	}
	internalServerError(w, err)
}

func NotFoundRouter() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		webResponse := web.WebResponse{
			Code:   http.StatusNotFound,
			Status: "End Point Not Found",
		}
		helper.WriteToResponse(w, webResponse)
	}
}
func MethodNotAllowed() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusMethodNotAllowed)
		webResponse := web.WebResponse{
			Code:   http.StatusMethodNotAllowed,
			Status: "Method Not Allowed",
		}
		helper.WriteToResponse(w, webResponse)
	}
}

func renderError(w http.ResponseWriter, code int, status string, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	webResponse := web.WebResponse{
		Code:   code,
		Status: status,
		Data:   data,
	}
	helper.WriteToResponse(w, webResponse)
}

func validationErrorResponse(w http.ResponseWriter, exception ValidateFound) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusBadRequest)
	var result []string
	for _, errVal := range exception.Errors {
		result = append(result, errVal.Error())
	}
	webResponse := web.WebResponse{
		Code:   http.StatusBadRequest,
		Status: "Validation Error",
		Data:   result,
	}
	helper.WriteToResponse(w, webResponse)
}

func internalServerError(w http.ResponseWriter, err interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusInternalServerError)

	var data interface{}
	if e, ok := err.(error); ok {
		data = e.Error()
	} else {
		data = err
	}

	webResponse := web.WebResponse{
		Code:   http.StatusInternalServerError,
		Status: "Internal Server error",
		Data:   data,
	}
	helper.WriteToResponse(w, webResponse)
}
