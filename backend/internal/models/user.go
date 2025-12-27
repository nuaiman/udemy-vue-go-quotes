package models

import (
	"backend/internal/db"
	"backend/internal/utils"
	"database/sql"
	"errors"
	"time"
)

type User struct {
	ID           int64     `json:"id"`
	Email        string    `json:"email"`
	Password     string    `json:"-"`
	RefreshToken string    `json:"-"`
	CreatedAt    time.Time `json:"created_at"`
}

func GetUserById(userId int64) (*User, error) {
	u := &User{}

	row := db.DB.QueryRow("SELECT id, email, password, refresh_token, created_at FROM users WHERE id=?", userId)
	err := row.Scan(&u.ID, &u.Email, &u.Password, &u.RefreshToken, &u.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}

	return u, nil
}

func GetUserByEmail(email string) (*User, error) {
	u := &User{}

	row := db.DB.QueryRow("SELECT id, email, password, refresh_token, created_at FROM users WHERE email=?", email)
	err := row.Scan(&u.ID, &u.Email, &u.Password, &u.RefreshToken, &u.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}

	return u, nil
}

func GetUserByRefreshToken(refreshToken string) (*User, error) {
	u := &User{}

	row := db.DB.QueryRow("SELECT id, email, password, refresh_token, created_at FROM users WHERE refresh_token=?", refreshToken)
	err := row.Scan(&u.ID, &u.Email, &u.Password, &u.RefreshToken, &u.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}

	return u, nil
}

func CreateUser(email, password string) (*User, error) {
	hash, err := utils.HashPassword(password)
	if err != nil {
		return nil, err
	}

	res, err := db.DB.Exec("INSERT INTO users (email, password) VALUES (?, ?)", email, hash)
	if err != nil {
		return nil, err
	}

	id, _ := res.LastInsertId()

	return &User{ID: id, Email: email, Password: hash}, nil
}

func UpdateUserRefreshToken(userId int64, token string) error {
	_, err := db.DB.Exec("UPDATE users SET refresh_token=? WHERE id=?", token, userId)
	return err
}

func DeleteRefreshToken(userId int64) error {
	_, err := db.DB.Exec("UPDATE users SET refresh_token=NULL WHERE id=?", userId)
	return err
}
