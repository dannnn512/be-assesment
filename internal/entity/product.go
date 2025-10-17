package entity

import (
	"errors"
	"strings"
)

type Product struct {
	ID    int32   `json:"id"`
	Name  string  `json:"name"`
	Price float64 `json:"price"`
	Stock int32   `json:"stock"`
}

type CreateProduct struct {
	Name  string  `json:"name"`
	Price float64 `json:"price"`
	Stock int32   `json:"stock"`
}

func (p *Product) Validate() error {
	if p.Name == "" {
		return errors.New("Nama harus di isi")
	}

	const (
		str = "-"
	)

	checkStr := strings.Contains(string(p.Stock), "-")

	if checkStr == true {
		return errors.New("Tidak boleh berisi angka minus")
	}
	return nil
}
