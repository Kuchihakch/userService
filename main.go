package main

import (
	"fmt"
	"go-user/models"
	"go-user/repository"
	"go-user/services"
)

func main() {
	repo := repository.NewRepository()
	s := services.NewService(repo)
	s.AddUser(models.User{
		ID:    "user-1",
		Name:  "FelienZ",
		Email: "felienz@mail.com",
	})
	fmt.Println(s.FindAll())
	s.ActivateUser("user-1")
	s.AddUser(models.User{
		ID:    "user-2",
		Name:  "Kazu",
		Email: "Kazu@mail.com",
	})
	fmt.Println(s.FindAll())
}
