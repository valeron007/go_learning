package main

import (
	"fmt"
	"math/rand"
	"os"
	"time"
)

var MIN = 0
var MAX = 26

func random(min, max int) int {
	return rand.Intn(max-min) + min
}

func getString(length int64) string {
	startChar := "A"
	temp := ""
	var i int64 = 1
	for {
		myRand := random(MIN, MAX)
		newChar := string(startChar[0] + byte(myRand))
		temp = temp + newChar
		if i == length {
			break
		}
		i++
	}
	return temp
}

func main() {
	Hostname = "localhost"
	goPackage.Port = 5432
	goPackage.Username = "mtsouk"
	goPackage.Password = "pass"
	goPackage.Database = "go"

	data, err := post05.ListUsers()
	if err != nil {
		fmt.Println(err)
		return
	}

	for _, v := range data {
		fmt.Println(v)
	}

	SEED := time.Now().Unix()
	rand.Seed(SEED)
	random_username := getString(5)

	t := post05.Userdata{
		Username:    random_username,
		Name:        "Mihalis",
		Surname:     "Tsoukalos",
		Description: "This is me!"}
	id := post05.AddUser(t)
	if id == -1 {
		fmt.Println("There was an error adding user", t.Username)
	}

	err = post05.DeleteUser(id)
	if err != nil {
		fmt.Println(err)
	}

	// Попытка повторного удаления!
	err = post05.DeleteUser(id)
	if err != nil {
		fmt.Println(err)
	}

	// Попытка повторного удаления!
	err = post05.DeleteUser(id)
	if err != nil {
		fmt.Println(err)
	}

	id = post05.AddUser(t)
	if id == -1 {
		fmt.Println("There was an error adding user", t.Username)
	}

	t = post05.Userdata{
		Username:
		random_username,
		Name:
		"Mihalis",
		Surname:
		"Tsoukalos",
		Description: "This might not be me!"
	}

	err = goPackage.UpdateUser(t)
	if err != nil {
		fmt.Println(err)
	}

}
