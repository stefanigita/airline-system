package repository

import (
    "airline-system/internal/entity"
    "database/sql"
    "errors"
    "time"
)

var (
    ErrUserNotFound = errors.New("user not found")
    ErrUserExists   = errors.New("user already exists")
)

type UserRepository struct {
    db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
    return &UserRepository{db: db}
}

func (r *UserRepository) CreateUser(user *entity.User) error {
    query := `
        INSERT INTO users (name, email, password_hash, phone, is_admin, created_at)
        VALUES ($1, $2, $3, $4, $5, $6)
        RETURNING id
    `
    
    err := r.db.QueryRow(
        query,
        user.Name,
        user.Email,
        user.PasswordHash,
        user.Phone,
        user.IsAdmin,
        time.Now(),
    ).Scan(&user.ID)
    
    if err != nil {
        if err.Error() == "pq: duplicate key value violates unique constraint" {
            return ErrUserExists
        }
        return err
    }
    
    return nil
}

func (r *UserRepository) GetUserByEmail(email string) (*entity.User, error) {
    query := `
        SELECT id, name, email, password_hash, phone, is_admin, created_at
        FROM users WHERE email = $1
    `
    
    var user entity.User
    err := r.db.QueryRow(query, email).Scan(
        &user.ID,
        &user.Name,
        &user.Email,
        &user.PasswordHash,
        &user.Phone,
        &user.IsAdmin,
        &user.CreatedAt,
    )
    
    if err == sql.ErrNoRows {
        return nil, ErrUserNotFound
    }
    if err != nil {
        return nil, err
    }
    
    return &user, nil
}

func (r *UserRepository) GetUserByID(id int) (*entity.User, error) {
    query := `
        SELECT id, name, email, password_hash, phone, is_admin, created_at
        FROM users WHERE id = $1
    `
    
    var user entity.User
    err := r.db.QueryRow(query, id).Scan(
        &user.ID,
        &user.Name,
        &user.Email,
        &user.PasswordHash,
        &user.Phone,
        &user.IsAdmin,
        &user.CreatedAt,
    )
    
    if err == sql.ErrNoRows {
        return nil, ErrUserNotFound
    }
    if err != nil {
        return nil, err
    }
    
    return &user, nil
}

func (r *UserRepository) UpdateUser(user *entity.User) error {
    query := `
        UPDATE users 
        SET name = $1, phone = $2
        WHERE id = $3
    `
    
    _, err := r.db.Exec(query, user.Name, user.Phone, user.ID)
    return err
}