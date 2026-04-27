package catalog

import (
	"encoding/json"
	"net/http"

	"github.com/mytheresa/go-hiring-challenge/app/api"
	"github.com/mytheresa/go-hiring-challenge/models"
)

type CategoryHandler struct {
	repo models.CategoryRepository
}

func NewCategoryHandler(r models.CategoryRepository) *CategoryHandler {
	return &CategoryHandler{repo: r}
}

func (h *CategoryHandler) HandleList(w http.ResponseWriter, r *http.Request) {
	categories, err := h.repo.GetAllCategories()
	if err != nil {
		api.ErrorResponse(w, http.StatusInternalServerError, "failed to fetch categories")
		return
	}
	api.OKResponse(w, categories)
}

func (h *CategoryHandler) HandleCreate(w http.ResponseWriter, r *http.Request) {
	var category models.Category

	if err := json.NewDecoder(r.Body).Decode(&category); err != nil {
		api.ErrorResponse(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if category.Code == "" || category.Name == "" {
		api.ErrorResponse(w, http.StatusBadRequest, "category code and name are required")
		return
	}

	if err := h.repo.CreateCategory(&category); err != nil {
		api.ErrorResponse(w, http.StatusInternalServerError, "could not create category")
		return
	}

	api.OKResponse(w, category)
}
