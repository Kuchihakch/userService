package repository

import (
	"errors"
	"go-user/models"
)

type InMemoryUserRepository struct {
	Repo map[string]*models.User
}

func NewRepository() *InMemoryUserRepository {
	return &InMemoryUserRepository{
		Repo: make(map[string]*models.User),
	}
}

// repo buta business logic, kalau eksistensi ok
func (u *InMemoryUserRepository) Create(user models.User) error {
	u.Repo[user.ID] = &user
	return nil
}

func (u *InMemoryUserRepository) GetById(id string) (models.User, error) {
	if d, exist := u.Repo[id]; exist {
		return *d, nil
	}
	return models.User{}, errors.New("User Not Found")
}

func (u *InMemoryUserRepository) GetAll() []models.User {
	res := []models.User{}
	for _, v := range u.Repo {
		res = append(res, *v)
	}
	return res
}

func (u *InMemoryUserRepository) Activate(id string) error {
	if d, exist := u.Repo[id]; exist {
		d.IsActive = true
		return nil
	}
	return errors.New("User Not Found")
}

func (u *InMemoryUserRepository) DeActivate(id string) error {
	if d, exist := u.Repo[id]; exist {
		d.IsActive = false
		return nil
	}
	return errors.New("User Not Found")
}

func (u *InMemoryUserRepository) Delete(id string) error {
	if _, exist := u.Repo[id]; exist {
		delete(u.Repo, id)
		return nil
	}
	return errors.New("User Not Found")
}
