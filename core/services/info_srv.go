package services

import (
	"backend/core/models"
	"backend/core/repositories"
	"strconv"
	"time"
)

type infoSrv struct {
	infoRepo repositories.InfoRepository
}

func NewInfoService(infoRepo repositories.InfoRepository) InfoService {
	return infoSrv{infoRepo: infoRepo}
}

func (s infoSrv) Create(payload models.SrvCreateInfoModel) (result models.SrvInfoModel, err error) {
	dateOfBirth, _ := time.Parse("2006-01-02", payload.DateOfBirth)
	payloadCreate := models.RepoCreateInfoModel{
		Name:        payload.Name,
		Address:     payload.Address,
		DateOfBirth: dateOfBirth,
	}
	res, err := s.infoRepo.Create(payloadCreate)
	if err != nil {
		return result, err
	}
	result = models.SrvInfoModel{
		Id:          strconv.Itoa(res.Id),
		Name:        res.Name,
		Address:     res.Address,
		DateOfBirth: res.DateOfBirth.Format("2006-01-02"),
	}
	return result, nil
}

func (s infoSrv) Gets() (result []models.SrvInfoModel, err error) {
	res, err := s.infoRepo.Gets()
	if err != nil {
		return result, err
	}

	for _, v := range res {
		result = append(result, models.SrvInfoModel{
			Id:          strconv.Itoa(v.Id),
			Name:        v.Name,
			Address:     v.Address,
			DateOfBirth: v.DateOfBirth.Format("2006-01-02"),
		})
	}
	return result, nil
}
