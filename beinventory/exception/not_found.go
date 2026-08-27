package exception

type NotFound struct {
	Message string
}

func (e NotFound) Error() string {
	return e.Message
}

func NewNotFound(message string) NotFound {
	return NotFound{
		Message: message,
	}
}
