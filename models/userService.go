package models

type UserService interface {
	AddUser(user User) error
	FindById(id string) (User, error)
	FindAll() []User
	ActivateUser(id string) error
	DeActivateUser(id string) error
	DeleteUser(id string) error
}
