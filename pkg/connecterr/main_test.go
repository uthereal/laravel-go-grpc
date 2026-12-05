package connecterr_test

// stubStatusError implements statusCoder for testing ToConnectError.
type stubStatusError struct {
	code int
	msg  string
}

// Error returns the stub error message.
func (e stubStatusError) Error() string {
	return e.msg
}

// StatusCode returns the stub HTTP status code.
func (e stubStatusError) StatusCode() int {
	return e.code
}
