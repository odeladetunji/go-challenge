package dto

import (
	"github.com/mytheresa/go-hiring-challenge/models"
)

type CatalogProducts struct {
	Total    int64            `json:"total"`
	Products []models.Product `json:"products"`
}
