package storage

import "errors"

var (
	ErrURLNotFound = errors.New("URL not Found")
	ErrURLExists   = errors.New("URL already exists")
)
