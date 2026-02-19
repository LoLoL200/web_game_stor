package base

import (
	"github.com/stretchr/testify/mock"
)

type MockProductStructur struct {
	mock.Mock
}

func (m *MockProductStructur) GetAll() ([]Product, error) {
	args := m.Called()
	return args.Get(0).([]Product), args.Error(1)
}
