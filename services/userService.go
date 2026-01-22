package services

import (
	"errors"
	"go-user/models"
)

type UserServiceImpl struct {
	Repo models.UserRepository
}

func NewService(repo models.UserRepository) *UserServiceImpl {
	return &UserServiceImpl{
		Repo: repo,
	}
}

func (s *UserServiceImpl) FindById(id string) (models.User, error) {
	if id == "" {
		return models.User{}, errors.New("ID Required")
	}
	d, err := s.Repo.GetById(id)
	return d, err
}

func (s *UserServiceImpl) FindAll() []models.User {
	return s.Repo.GetAll()
}

func (s *UserServiceImpl) AddUser(user models.User) error {
	if user.Email == "" || user.Name == "" {
		return errors.New("Invalid Register Payload")
	}
	// cek eksistensi di sini saja
	if _, err := s.Repo.GetById(user.ID); err == nil {
		return errors.New("User Id Already Exist")
	}
	return s.Repo.Create(user)
}

func (s *UserServiceImpl) ActivateUser(id string) error {
	if id == "" {
		return errors.New("ID Required")
	}
	err := s.Repo.Activate(id)
	if err != nil {
		return err
	}
	return nil
}

func (s *UserServiceImpl) DeActivateUser(id string) error {
	if id == "" {
		return errors.New("ID Required")
	}
	err := s.Repo.DeActivate(id)
	if err != nil {
		return err
	}
	return nil
}

func (s *UserServiceImpl) DeleteUser(id string) error {
	if id == "" {
		return errors.New("ID Required")
	}
	err := s.Repo.Delete(id)
	if err != nil {
		return err
	}
	return nil
}
