package models

import (
	"errors"
	"fmt"

	"github.com/SamuelRocca85/EventBooking/db"
	"github.com/SamuelRocca85/EventBooking/utils"
)

type User struct {
	ID       int64
	Email    string `binding:"required"`
	Password string `binding:"required"`
}

func (u *User) Save() error {
	query := "INSERT INTO users (email, password) VALUES (?, ?)"

	stmt, err := db.DB.Prepare(query)
	if err != nil {
		return err
	}
	defer stmt.Close()

	hashPasswd, err := utils.HashPassword(u.Password)

	if err != nil {
		return err
	}

	res, err := stmt.Exec(u.Email, hashPasswd)

	if err != nil {
		return err
	}

	userId, err := res.LastInsertId()
	u.ID = userId
	return err
}

func (u *User) ValidateCredentials() error {
	query := "SELECT id, password FROM users WHERE email = ?"

	res := db.DB.QueryRow(query, u.Email)

	var userHashPasswd string
	err := res.Scan(&u.ID, &userHashPasswd)

	if err != nil {
		return errors.New("credentials invalid")
	}
	fmt.Println(userHashPasswd)

	if !utils.ComparePasswords(userHashPasswd, u.Password) {
		return errors.New("credentials invalid")
	}

	return nil
}
