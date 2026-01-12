package models

import "errors"

var (
	CategoryNotFoundError = errors.New("category not found")
	ProductNotFoundError  = errors.New("product not found")
)
