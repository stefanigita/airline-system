package service

import (
    "airline-system/internal/entity"
    "airline-system/internal/repository"
    "errors"
    "time"
    
    "github.com/golang-jwt/jwt/v5"
    "golang.org/x/crypto/bcrypt"
)

type AuthService struct {
    userRepo  *repository.UserRepository
    jwtSecret string
}

func NewAuthService(userRepo *repository.UserRepository, jwtSecret string) *AuthService {
    return &AuthService{
        userRepo:  userRepo,
        jwtSecret: jwtSecret,
    }
}

func (s *AuthService) Register(req *entity.UserRegisterRequest) error {
    existingUser, _ := s.userRepo.GetUserByEmail(req.Email)
    if existingUser != nil {
        return errors.New("user already exists")
    }
    
    hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
    if err != nil {
        return err
    }
    
    user := &entity.User{
        Name:         req.Name,
        Email:        req.Email,
        PasswordHash: string(hashedPassword),
        Phone:        req.Phone,
        IsAdmin:      false,
    }
    
    return s.userRepo.CreateUser(user)
}

func (s *AuthService) Login(req *entity.UserLoginRequest) (string, *entity.UserResponse, error) {
    user, err := s.userRepo.GetUserByEmail(req.Email)
    if err != nil {
        return "", nil, errors.New("invalid credentials")
    }
    
    if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
        return "", nil, errors.New("invalid credentials")
    }
    
    token, err := s.generateJWT(user)
    if err != nil {
        return "", nil, err
    }
    
    userResponse := &entity.UserResponse{
        ID:      user.ID,
        Name:    user.Name,
        Email:   user.Email,
        Phone:   user.Phone,
        IsAdmin: user.IsAdmin,
    }
    
    return token, userResponse, nil
}

func (s *AuthService) GetProfile(userID int) (*entity.UserResponse, error) {
    user, err := s.userRepo.GetUserByID(userID)
    if err != nil {
        return nil, err
    }
    
    return &entity.UserResponse{
        ID:      user.ID,
        Name:    user.Name,
        Email:   user.Email,
        Phone:   user.Phone,
        IsAdmin: user.IsAdmin,
    }, nil
}

func (s *AuthService) UpdateProfile(userID int, name, phone string) error {
    user, err := s.userRepo.GetUserByID(userID)
    if err != nil {
        return err
    }
    
    user.Name = name
    user.Phone = phone
    
    return s.userRepo.UpdateUser(user)
}

func (s *AuthService) ValidateToken(tokenString string) (*entity.JWTClaims, error) {
    claims := &entity.JWTClaims{}
    
    token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
        return []byte(s.jwtSecret), nil
    })
    
    if err != nil || !token.Valid {
        return nil, errors.New("invalid token")
    }
    
    return claims, nil
}

func (s *AuthService) generateJWT(user *entity.User) (string, error) {
    claims := &entity.JWTClaims{
        UserID:  user.ID,
        Email:   user.Email,
        IsAdmin: user.IsAdmin,
        RegisteredClaims: jwt.RegisteredClaims{
            ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
            IssuedAt:  jwt.NewNumericDate(time.Now()),
        },
    }
    
    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    return token.SignedString([]byte(s.jwtSecret))
}