package catalog

import (
	"net/http"

	"github.com/mytheresa/go-hiring-challenge/app/api"
	"github.com/mytheresa/go-hiring-challenge/dto"
	"github.com/mytheresa/go-hiring-challenge/models"
)

type Response struct {
	Products []Product `json:"products"`
}

type Product struct {
	Code  string  `json:"code"`
	Price float64 `json:"price"`
}

type CatalogHandler struct {
	repo models.ProductsRepository
}

func NewCatalogHandler(r models.ProductsRepository) *CatalogHandler {
	return &CatalogHandler{
		repo: r,
	}
}

func (h *CatalogHandler) HandleGet(w http.ResponseWriter, r *http.Request) {
	f := h.parseQueryParams(r)

	products, total, err := h.repo.GetAllProducts(f.Offset, f.Limit, f.Category, f.MaxPrice)
	if err != nil {
		api.ErrorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}

	catalogProducts := dto.CatalogProducts{
		Total:    total,
		Products: products,
	}

	api.OKResponse(w, catalogProducts)
}

func (h *CatalogHandler) HandleGetByCode(w http.ResponseWriter, r *http.Request) {
	query := h.parsePathParams(r)

	product, err := h.repo.GetProductByCode(query["code"])
	if err != nil {
		api.ErrorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}

	product.ApplyPriceInheritance()

	api.OKResponse(w, product)
}
