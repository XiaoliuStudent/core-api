package service

import (
	"core-api/internal/model"
	"core-api/internal/repo"
)

type UserService struct {
	repo *repo.UserRepo
}

func NewUserService(repo *repo.UserRepo) *UserService {
	return &UserService{repo: repo}
}

func (s *UserService) Create(username string, email string) (*model.User, error) {
	user := model.User{
		Username: username,
		Email:    email,
	}
	return &user, s.repo.Create(&user)
}

func (s *UserService) Get(id int) (*model.User, error) {
	return s.repo.FindByID(id)
}

func (s *UserService) List() ([]model.User, error) {
	return s.repo.List()
}
func (s *UserService) Update(id int, email string) error {
	user, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}
	user.Email = email
	return s.repo.Update(user)
}

func (s *UserService) Delete(id int) error {
	return s.repo.Delete(id)
}
