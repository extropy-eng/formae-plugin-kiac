package domain

func MakeErrorKindInvalidRequest() ErrorKind {
	return ErrorKind{Tag: ErrorKindInvalidRequest}
}

func MakeErrorKindNotFound() ErrorKind {
	return ErrorKind{Tag: ErrorKindNotFound}
}

func MakeErrorKindDependencyFailure() ErrorKind {
	return ErrorKind{Tag: ErrorKindDependencyFailure}
}

func MakeErrorKindAlreadyExists() ErrorKind {
	return ErrorKind{Tag: ErrorKindAlreadyExists}
}

func MakeErrorKindServiceTimeout() ErrorKind {
	return ErrorKind{Tag: ErrorKindServiceTimeout}
}

func MakeErrorKindNetworkFailure() ErrorKind {
	return ErrorKind{Tag: ErrorKindNetworkFailure}
}

func MakeErrorKindAccessDenied() ErrorKind {
	return ErrorKind{Tag: ErrorKindAccessDenied}
}

func MakeErrorKindGeneralServiceException() ErrorKind {
	return ErrorKind{Tag: ErrorKindGeneralServiceException}
}

func MakeErrorKindNotUpdatable() ErrorKind {
	return ErrorKind{Tag: ErrorKindNotUpdatable}
}

func MakeErrorKindInternalFailure() ErrorKind {
	return ErrorKind{Tag: ErrorKindInternalFailure}
}

type ErrorKindTag uint8

const (
	ErrorKindInvalidRequest ErrorKindTag = iota
	ErrorKindNotFound
	ErrorKindDependencyFailure
	ErrorKindAlreadyExists
	ErrorKindServiceTimeout
	ErrorKindNetworkFailure
	ErrorKindAccessDenied
	ErrorKindGeneralServiceException
	ErrorKindNotUpdatable
	ErrorKindInternalFailure
)

type ErrorKind struct {
	Tag ErrorKindTag
}

type Failure struct {
	Kind    ErrorKind
	Message string
}

func (f Failure) Error() string {
	return f.Message
}

func Fail(kind ErrorKind, message string) Failure {
	return Failure{
		Kind:    kind,
		Message: message,
	}
}
