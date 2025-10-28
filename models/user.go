package models

import (
	"database/sql"
	"errors"

	"example.com/events-api/db"
	"example.com/events-api/utils"
)

type User struct {
	ID       int64
	Email    string `binding:"required"`
	Password string `binding:"required"`
}

func (user User) Save() error {
	query := `INSERT INTO users(email,password) VALUES(?,?)`

	smtp, err := db.DB.Prepare(query)

	if err != nil {
		return err
	}

	defer smtp.Close()

	hashPassword, err := utils.HashPassword(user.Password)

	if err != nil {
		return err
	}

	result, err := smtp.Exec(user.Email, hashPassword)

	if err != nil {
		return err
	}

	userId, err := result.LastInsertId()

	if err != nil {
		return err
	}

	user.ID = userId

	return nil

}


func (user *User) ValidateCredentials() error {
	query := "SELECT id, password FROM users WHERE email = ?"

	row := db.DB.QueryRow(query, user.Email)

	var retrievedPassword string

	err := row.Scan(&user.ID, &retrievedPassword)

	if err != nil {
		if err == sql.ErrNoRows {
			return errors.New("invalid email")
		}
		return err
	}

	passwordIsValid := utils.CheckPasswordHash(user.Password, retrievedPassword)

	if !passwordIsValid {
		return errors.New("invalid password")
	}

	return nil
}