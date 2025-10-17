package entity

import (
	"errors"
)

var (
	ErrNameRequired = errors.New("Nama harus di isi")
	ErrStockRequired = errors.New("Stok harus di isi")
)
