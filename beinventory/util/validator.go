package util

import (
	"fmt"
	"regexp"

	"github.com/Jehanv60/exception"
	"github.com/Jehanv60/helper"
	"github.com/go-playground/validator/v10"
)

func ValidateAlphanumdash(fl validator.FieldLevel) bool {
	validation := fl.Field().String()
	simbol, err := regexp.Compile("^[-a-zA-Z0-9 _]*$")
	helper.PanicError(err)
	result := simbol.MatchString(validation)
	return result
}

func ValidateRequest(err error) error {
	ErrorResponse := exception.ErrorResponse{}
	if err != nil {
		for _, errVal := range err.(validator.ValidationErrors) {
			errMsg := getErrorMessage(errVal)
			ErrorResponse.Errors = append(ErrorResponse.Errors, exception.ErrorDetail{
				Field: errVal.Field(),
				Err:   errMsg,
			})
		}
		ErrorResponse.Message = fmt.Sprintf("Validation Error")
		return &ErrorResponse
	}
	return nil
}

func getErrorMessage(errVal validator.FieldError) string {
	switch errVal.Tag() {
	case "alphanumdash":
		return fmt.Sprintf("%s:Format Tidak Boleh Pakai Simbol", errVal.Field())
	case "email":
		return fmt.Sprintf("%s:Format Harus Email", errVal.Field())
	case "required":
		return fmt.Sprintf("%s:Tidak Boleh Kosong", errVal.Field())
	case "alphanum":
		return fmt.Sprintf("%s:Tidak Boleh Spasi dan Simbol", errVal.Field())
	case "gte":
		return fmt.Sprintf("%s:Angka Tidak Boleh Mines", errVal.Field())
	case "lte":
		return fmt.Sprintf("%s:Angka Tidak Boleh Melebihi %s", errVal.Field(), errVal.Param())
	default:
		return fmt.Sprintf("error Pada Field: %s Dan Err :%s", errVal.Field(), errVal)
	}
}
