package catalog

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/mytheresa/go-hiring-challenge/models"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type MockRepo struct {
	mock.Mock
}

func (m *MockRepo) GetAllProducts(o, l int, c string, p float64) ([]models.Product, int64, error) {
	return nil, 0, nil
}

func (m *MockRepo) GetProductByCode(code string) (*models.Product, error) {
	args := m.Called(code)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Product), args.Error(1)
}

func TestHandleGetByCodeAndPriceInheritance(t *testing.T) {
	mockRepo := new(MockRepo)
	h := NewCatalogHandler(mockRepo)

	t.Run("should inherit price from product when variant price is zero", func(t *testing.T) {
		parentPrice := decimal.NewFromInt(100)
		testProduct := &models.Product{
			Code:  "PROD001",
			Price: parentPrice,
			Variants: []models.Variant{
				{SKU: "SKU001A", Price: decimal.Zero}, // This one should inherit
			},
		}
		mockRepo.On("GetProductByCode", "PROD001").Return(testProduct, nil)

		recorder := httptest.NewRecorder()
		req := httptest.NewRequest("GET", "/catalog/PROD001", nil)

		h.HandleGetByCode(recorder, req)

		assert.Equal(t, http.StatusOK, recorder.Code)

		assert.True(t, testProduct.Variants[0].Price.Equal(parentPrice), "Variant should have inherited the price")
	})

	t.Run("should return 404 when product code does not exist", func(t *testing.T) {
		mockRepo.On("GetProductByCode", "MISSING").Return((*models.Product)(nil), assert.AnError)

		recorder := httptest.NewRecorder()
		req := httptest.NewRequest("GET", "/catalog/MISSING", nil)

		h.HandleGetByCode(recorder, req)

		assert.Equal(t, http.StatusNotFound, recorder.Code)
	})
}
