package connecterr

// statusCoder matches errors that expose an HTTP status code.
type statusCoder interface {
	error
	// StatusCode returns the HTTP status code associated with the error.
	StatusCode() int
}
