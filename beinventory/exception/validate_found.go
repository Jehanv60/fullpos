package exception

type ValidateFound struct {
	Errors []error
}

func (e ValidateFound) Error() string {
	return "Validation Error"
}

func NewValidateFound(errCatch []error) ValidateFound {
	return ValidateFound{
		Errors: errCatch,
	}
}
