package service

import (
	"go-automation-platform/internal/models"
	"go-automation-platform/internal/repository"
)

func CreateUser(user models.User) error {
	return repository.CreateUser(user)
}

func GetUsers() ([]models.User, error) {
	return repository.GetUsers()
}
func GetUserByID(id int) (models.User, error) {
	return repository.GetUserByID(id)
}

func UpdateUser(id int, user models.User) error {
	return repository.UpdateUser(id, user)
}

func DeleteUser(id int) error {
	return repository.DeleteUser(id)
}
