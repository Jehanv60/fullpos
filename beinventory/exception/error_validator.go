package exception

type ErrorResponse struct {
	Message string        `json:"message"`
	Errors  []ErrorDetail `json:"errors"`
}

type ErrorDetail struct {
	Field string `json:"field"`
	Err   string `json:"error"`
}

func (e *ErrorResponse) Error() string {
	// if e.Message != nil {
	// 	return e.Message.Error()
	// }
	return e.Message
}
