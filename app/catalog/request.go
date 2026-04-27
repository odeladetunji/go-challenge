package catalog

import (
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

type ProductFilters struct {
	Limit    int
	Offset   int
	Category string
	MaxPrice float64
}

func (h *CatalogHandler) parseQueryParams(r *http.Request) ProductFilters {
	query := r.URL.Query()

	// Limit Logic
	limit, _ := strconv.Atoi(query.Get("limit"))
	if limit <= 0 {
		limit = 10
	} else if limit > 100 {
		limit = 100
	}

	//Offset Logic
	offset, _ := strconv.Atoi(query.Get("offset"))
	if offset < 0 {
		offset = 0
	}

	//Filter Logic
	category := query.Get("category")
	maxPrice, _ := strconv.ParseFloat(query.Get("price_less_than"), 64)

	return ProductFilters{
		Limit:    limit,
		Offset:   offset,
		Category: category,
		MaxPrice: maxPrice,
	}
}

func (h *CatalogHandler) parsePathParams(r *http.Request) map[string]string {
	return mux.Vars(r)
}
