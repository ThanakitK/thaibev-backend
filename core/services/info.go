package services

import "backend/core/models"

type InfoService interface {
	Create(payload models.SrvCreateInfoModel) (result models.SrvInfoModel, err error)

	Gets() (result []models.SrvInfoModel, err error)
}
