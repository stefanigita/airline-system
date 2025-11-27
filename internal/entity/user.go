package entity

import (
    "time"

    "github.com/golang-jwt/jwt/v5"
)

type User struct {
    ID           int       `json:"id" db:"id"`
    Name         string    `json:"name" db:"name"`
    Email        string    `json:"email" db:"email"`
    PasswordHash string    `json:"-" db:"password_hash"`
    Phone        string    `json:"phone" db:"phone"`
    IsAdmin      bool      `json:"is_admin" db:"is_admin"`
    CreatedAt    time.Time `json:"created_at" db:"created_at"`
}

type UserRegisterRequest struct {
    Name     string `json:"name" binding:"required"`
    Email    string `json:"email" binding:"required,email"`
    Password string `json:"password" binding:"required,min=6"`
    Phone    string `json:"phone" binding:"required"`
}

type UserLoginRequest struct {
    Email    string `json:"email" binding:"required,email"`
    Password string `json:"password" binding:"required"`
}

type UserResponse struct {
    ID      int    `json:"id"`
    Name    string `json:"name"`
    Email   string `json:"email"`
    Phone   string `json:"phone"`
    IsAdmin bool   `json:"is_admin"`
}

type JWTClaims struct {
    UserID  int    `json:"user_id"`
    Email   string `json:"email"`
    IsAdmin bool   `json:"is_admin"`
    jwt.RegisteredClaims
}