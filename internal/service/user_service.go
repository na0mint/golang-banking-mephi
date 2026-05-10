package service

import (
	"errors"
	"fmt"

	"github.com/sirupsen/logrus"
	"golang-banking-mephi/internal/models"
	"golang-banking-mephi/internal/repository"
)

type UserService struct {
	userRepo  *repository.UserRepository
	jwtSecret string
	log       *logrus.Logger
}

func NewUserService(userRepo *repository.UserRepository, jwtSecret string, log *logrus.Logger) *UserService {
	return &UserService{userRepo: userRepo, jwtSecret: jwtSecret, log: log}
}

func (s *UserService) Register(req *models.RegisterRequest) (*models.AuthResponse, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("валидация: %w", err)
	}

	emailExists, err := s.userRepo.EmailExists(req.Email)
	if err != nil {
		return nil, fmt.Errorf("проверка email: %w", err)
	}
	if emailExists {
		return nil, errors.New("email уже зарегистрирован")
	}

	usernameExists, err := s.userRepo.UsernameExists(req.Username)
	if err != nil {
		return nil, fmt.Errorf("проверка имени пользователя: %w", err)
	}
	if usernameExists {
		return nil, errors.New("имя пользователя уже занято")
	}

	hash, err := HashPassword(req.Password)
	if err != nil {
		return nil, fmt.Errorf("хеширование пароля: %w", err)
	}

	user := &models.User{
		Username:     req.Username,
		Email:        req.Email,
		PasswordHash: hash,
	}
	if err := s.userRepo.Create(user); err != nil {
		if errors.Is(err, repository.ErrEmailExists) {
			return nil, errors.New("email уже зарегистрирован")
		}
		if errors.Is(err, repository.ErrUsernameExists) {
			return nil, errors.New("имя пользователя уже занято")
		}
		return nil, fmt.Errorf("создание пользователя: %w", err)
	}

	token, err := GenerateJWT(user.ID, s.jwtSecret)
	if err != nil {
		return nil, fmt.Errorf("генерация токена: %w", err)
	}

	s.log.WithFields(logrus.Fields{
		"user_id":  user.ID,
		"username": user.Username,
	}).Info("Пользователь зарегистрирован")

	return &models.AuthResponse{Token: token, User: user}, nil
}

func (s *UserService) Login(req *models.LoginRequest) (*models.AuthResponse, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("валидация: %w", err)
	}

	user, err := s.userRepo.GetByEmail(req.Email)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, errors.New("неверные учётные данные")
		}
		return nil, fmt.Errorf("получение пользователя: %w", err)
	}

	if err := CheckPassword(user.PasswordHash, req.Password); err != nil {
		return nil, errors.New("неверные учётные данные")
	}

	token, err := GenerateJWT(user.ID, s.jwtSecret)
	if err != nil {
		return nil, fmt.Errorf("генерация токена: %w", err)
	}

	s.log.WithField("user_id", user.ID).Info("Пользователь вошёл в систему")

	return &models.AuthResponse{Token: token, User: user}, nil
}

func (s *UserService) GetByID(id string) (*models.User, error) {
	return s.userRepo.GetByID(id)
}
