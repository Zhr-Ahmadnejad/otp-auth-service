package services

import (
	"errors"
	"regexp"

	"otp-auth-service/internal/models"
	"otp-auth-service/internal/repositories"

	"gorm.io/gorm"
)

type UserService struct {
	UserRepo repositories.UserRepository
}

func NewUserService(userRepo repositories.UserRepository) *UserService {
	return &UserService{UserRepo: userRepo}
}

func (s *UserService) GetUserByID(id string) (*models.User, error) {
	return s.UserRepo.GetByID(id)
}

func (s *UserService) GetUsers(limit, offset int, search string) ([]models.User, int64, error) {
	return s.UserRepo.GetAll(limit, offset, search)
}

func (s *UserService) CreateUser(phone, name string) (*models.User, error) {
	re := regexp.MustCompile(`^[+0-9][0-9]{5,}$`)
	if !re.MatchString(phone) {
		return nil, errors.New("invalid phone format")
	}

	if _, err := s.UserRepo.GetByPhone(phone); err == nil {
		return nil, errors.New("phone already exists")
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	user := &models.User{
		PhoneNumber: phone,
		Name:        name,
	}
	if err := s.UserRepo.Create(user); err != nil {
		return nil, err
	}
	return user, nil
}

func (s *UserService) UpdateUser(id, phone, name string) (*models.User, error) {
	u, err := s.UserRepo.GetByID(id)
	if err != nil {
		return nil, errors.New("user not found")
	}

	if phone != "" {
		re := regexp.MustCompile(`^[+0-9][0-9]{5,}$`)
		if !re.MatchString(phone) {
			return nil, errors.New("invalid phone format")
		}
		u.PhoneNumber = phone
	}
	u.Name = name

	if err := s.UserRepo.Update(u); err != nil {
		return nil, err
	}
	return u, nil
}

func (s *UserService) DeleteUser(id string) error {
	if _, err := s.UserRepo.GetByID(id); err != nil {
		return errors.New("user not found")
	}
	return s.UserRepo.Delete(id)
}
