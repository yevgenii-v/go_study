package main

import (
	"fmt"

	"github.com/google/uuid"
)

type User struct {
	ID   string
	Name string
}

func main() {
	u1 := NewUser("Yevgenii")
	u2 := NewUser("Yeva")
	u3 := NewUser("Mako")

	fmt.Println("Генератор користувачів")
	fmt.Println("User #1:", u1)
	fmt.Println("User #2:", u2)

	fmt.Println("User #3:", u3)

	fmt.Println("ID однакові:", u1.ID == u2.ID)
}

func NewUser(name string) User {
	return User{
		ID:   uuid.NewString(),
		Name: name,
	}
}
