package repositories

import (
	"backend/core/models"

	"github.com/stretchr/testify/mock"
)

type infoRepoMock struct {
	mock.Mock
}

func NewInfoRepositoryMock() *infoRepoMock {
	return &infoRepoMock{}
}

func (m *infoRepoMock) Create(payload models.RepoCreateInfoModel) (result models.RepoInfoModel, err error) {
	args := m.Called(payload)
	return args.Get(0).(models.RepoInfoModel), args.Error(1)
}

func (m *infoRepoMock) Gets() (result []models.RepoInfoModel, err error) {
	args := m.Called()
	return args.Get(0).([]models.RepoInfoModel), args.Error(1)
}
