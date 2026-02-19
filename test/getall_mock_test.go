package test

import (
	"testing"
	"web_game_store/base"

	"github.com/stretchr/testify/assert"
)

func TestGetAllMock(t *testing.T) {
	// Create Mock
	mockRepo := new(base.MockProductStructur)

	// Settings to Mock
	mockRepo.On("GetAll").Return(base.Products, nil)

	// Method GetAll
	result, err := mockRepo.GetAll()

	// Cheking result
	assert.NoError(t, err)
	assert.Equal(t, len(base.Products), len(result))
	assert.Equal(t, "FIFA 2026", result[0].Name)

	// Checking that all expected calls were completed
	mockRepo.AssertExpectations(t)
}
