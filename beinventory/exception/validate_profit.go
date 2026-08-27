package exception

type NotEqual struct {
	Message string
}

func (e NotEqual) Error() string {
	return e.Message
}

func NewNotEqual(message string) NotEqual {
	return NotEqual{
		Message: message,
	}
}
