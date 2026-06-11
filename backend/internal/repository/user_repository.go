package repository

import (
	"fitnessapi/internal/model"

	"gorm.io/gorm"
)

type UserRepository struct{ db *gorm.DB }

func NewUserRepository(db *gorm.DB) UserRepository { return UserRepository{db: db} }

func (r UserRepository) Find(id uint) (model.User, error) {
	var user model.User
	return user, r.db.First(&user, id).Error
}

func (r UserRepository) Update(user *model.User) error { return r.db.Save(user).Error }
