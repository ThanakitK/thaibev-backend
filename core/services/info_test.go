package services_test

import (
	"backend/core/models"
	"backend/core/repositories"
	"backend/core/services"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func Test_Create(t *testing.T) {
	type test struct {
		Name  string
		Input models.SrvCreateInfoModel
		Mock  struct {
			Create struct {
				Input  models.RepoCreateInfoModel
				Output models.RepoInfoModel
				Error  error
			}
		}
		Output models.SrvInfoModel
		Error  error
	}

	date, _ := time.Parse("2006-02-01", "2006-02-01")
	cases := []test{
		{
			Name: "create success",
			Input: models.SrvCreateInfoModel{
				Name:        "test",
				Address:     "test address",
				DateOfBirth: "2006-01-02",
			},
			Mock: struct {
				Create struct {
					Input  models.RepoCreateInfoModel
					Output models.RepoInfoModel
					Error  error
				}
			}{
				Create: struct {
					Input  models.RepoCreateInfoModel
					Output models.RepoInfoModel
					Error  error
				}{
					Input: models.RepoCreateInfoModel{
						Name:        "test",
						Address:     "test address",
						DateOfBirth: date,
					},
					Output: models.RepoInfoModel{
						Id:          1,
						Name:        "test",
						Address:     "test address",
						DateOfBirth: date,
					},
					Error: nil,
				},
			},
			Output: models.SrvInfoModel{
				Id:          "1",
				Name:        "test",
				Address:     "test address",
				DateOfBirth: "2006-01-02",
			},
			Error: nil,
		},
		{
			Name: "error create",
			Input: models.SrvCreateInfoModel{
				Name:        "test",
				Address:     "test address",
				DateOfBirth: "2006-01-02",
			},
			Mock: struct {
				Create struct {
					Input  models.RepoCreateInfoModel
					Output models.RepoInfoModel
					Error  error
				}
			}{
				Create: struct {
					Input  models.RepoCreateInfoModel
					Output models.RepoInfoModel
					Error  error
				}{
					Input: models.RepoCreateInfoModel{
						Name:        "test",
						Address:     "test address",
						DateOfBirth: date,
					},
					Output: models.RepoInfoModel{},
					Error:  errors.New("error"),
				},
			},
			Output: models.SrvInfoModel{},
			Error:  errors.New("error"),
		},
	}

	for _, c := range cases {
		t.Run(c.Name, func(t *testing.T) {
			infoRepo := repositories.NewInfoRepositoryMock()
			infoRepo.On("Create", c.Mock.Create.Input).Return(c.Mock.Create.Output, c.Mock.Create.Error)
			infonSrv := services.NewInfoService(infoRepo)

			//  TODO Acctual Test Case ========================================
			result, err := infonSrv.Create(c.Input)
			assert.Equal(t, c.Output, result)
			assert.Equal(t, c.Mock.Create.Error, err)
		})
	}
}

func Test_Gets(t *testing.T) {
	type test struct {
		Name string
		Mock struct {
			Gets struct {
				Output []models.RepoInfoModel
				Error  error
			}
		}
		Output []models.SrvInfoModel
		Error  error
	}

	date, _ := time.Parse("2006-02-01", "2006-02-01")
	cases := []test{
		{
			Name: "gets success",
			Mock: struct {
				Gets struct {
					Output []models.RepoInfoModel
					Error  error
				}
			}{
				Gets: struct {
					Output []models.RepoInfoModel
					Error  error
				}{
					Output: []models.RepoInfoModel{
						{
							Id:          1,
							Name:        "test",
							Address:     "test address",
							DateOfBirth: date,
						},
					},
					Error: nil,
				},
			},
			Output: []models.SrvInfoModel{
				{
					Id:          "1",
					Name:        "test",
					Address:     "test address",
					DateOfBirth: "2006-01-02",
				},
			},
			Error: nil,
		},
		{
			Name: "error gets",
			Mock: struct {
				Gets struct {
					Output []models.RepoInfoModel
					Error  error
				}
			}{
				Gets: struct {
					Output []models.RepoInfoModel
					Error  error
				}{
					Output: []models.RepoInfoModel{},
					Error:  errors.New("error"),
				},
			},
			Output: nil,
			Error:  errors.New("error"),
		},
	}

	for _, c := range cases {
		t.Run(c.Name, func(t *testing.T) {
			infoRepo := repositories.NewInfoRepositoryMock()
			infoRepo.On("Gets").Return(c.Mock.Gets.Output, c.Mock.Gets.Error)
			infonSrv := services.NewInfoService(infoRepo)

			//  TODO Acctual Test Case ========================================
			result, err := infonSrv.Gets()
			assert.Equal(t, c.Output, result)
			assert.Equal(t, c.Mock.Gets.Error, err)
		})
	}
}
