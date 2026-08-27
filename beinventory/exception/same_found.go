package exception

type SameFound struct {
	Message string
}

func (e SameFound) Error() string {
	return e.Message
}

func NewSameFound(message string) SameFound {
	return SameFound{
		Message: message,
	}
}
