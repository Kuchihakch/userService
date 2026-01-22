package models

type UserRepository interface {
	Create(user User) error
	GetById(id string) (User, error)
	GetAll() []User
	Activate(id string) error
	DeActivate(id string) error
	Delete(id string) error
}
