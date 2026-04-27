package catalog

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/mytheresa/go-hiring-challenge/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// Mock definition
type MockCategoryRepo struct {
	mock.Mock
}

func (m *MockCategoryRepo) GetAllCategories() ([]models.Category, error) {
	args := m.Called()
	return args.Get(0).([]models.Category), args.Error(1)
}

func (m *MockCategoryRepo) CreateCategory(cat *models.Category) error {
	args := m.Called(cat)
	return args.Error(0)
}

func TestCategoryHandler(t *testing.T) {
	mockRepo := new(MockCategoryRepo)
	h := NewCategoryHandler(mockRepo)

	t.Run("successful list of categories", func(t *testing.T) {
		mockRepo.On("GetAllCategories").Return([]models.Category{
			{Code: "CLOTHING", Name: "Clothing"},
		}, nil).Once()

		w := httptest.NewRecorder()
		req := httptest.NewRequest("GET", "/categories", nil)

		h.HandleList(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.Contains(t, w.Body.String(), "CLOTHING")
	})

	t.Run("successful category creation", func(t *testing.T) {
		newCat := &models.Category{Code: "NEW", Name: "New Category"}
		mockRepo.On("CreateCategory", mock.AnythingOfType("*models.Category")).Return(nil).Once()

		body, _ := json.Marshal(newCat)
		w := httptest.NewRecorder()
		req := httptest.NewRequest("POST", "/categories", bytes.NewBuffer(body))

		h.HandleCreate(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		mockRepo.AssertExpectations(t)
	})
}
