package service

import (
	"fitnessapi/internal/constants"
	"fitnessapi/internal/model"
	"fitnessapi/internal/repository"
)

type UserService struct{ repo repository.UserRepository }

func NewUserService(repo repository.UserRepository) UserService {
	return UserService{repo: repo}
}

func (s UserService) Find(id uint) (model.User, error) {
	return s.repo.Find(id)
}

func (s UserService) Update(user *model.User) error {
	return s.repo.Update(user)
}

func (s UserService) GetAge(userID uint) int {
	user, err := s.repo.Find(userID)
	if err != nil || user.Age <= 0 {
		return constants.DefaultAge
	}
	return user.Age
}
