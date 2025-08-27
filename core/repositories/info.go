package repositories

import "backend/core/models"

type InfoRepository interface {
	Create(payload models.RepoCreateInfoModel) (result models.RepoInfoModel, err error)

	Gets() (result []models.RepoInfoModel, err error)
}
