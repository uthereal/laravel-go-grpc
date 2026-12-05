package router

import "errors"

// ErrNilRouter indicates that a nil Laravel router was passed to Mount.
var ErrNilRouter = errors.New("laravel router cannot be nil")

// ErrEmptyPath indicates that an empty service mount path was provided.
var ErrEmptyPath = errors.New("connect service path cannot be empty")

// ErrNilHandler indicates that a nil HTTP handler was provided for a service.
var ErrNilHandler = errors.New("connect service handler cannot be nil")
