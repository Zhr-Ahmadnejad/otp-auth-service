package services

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"errors"
	"fmt"
	"time"

	"otp-auth-service/internal/models"
	"otp-auth-service/internal/repositories"

	"github.com/go-redis/redis/v8"
	"github.com/golang-jwt/jwt/v4"
	"gorm.io/gorm"
)

type AuthService struct {
	UserRepo  repositories.UserRepository
	Redis     *redis.Client
	JWTSecret string
}

func NewAuthService(userRepo repositories.UserRepository, rdb *redis.Client, secret string) *AuthService {
	return &AuthService{
		UserRepo:  userRepo,
		Redis:     rdb,
		JWTSecret: secret,
	}
}

func (s *AuthService) RequestOTP(phone string) error {
	if len(phone) < 6 {
		return errors.New("invalid phone")
	}

	ctx := context.Background()
	rateKey := fmt.Sprintf("otp:rate:%s", phone)
	pipe := s.Redis.TxPipeline()
	incr := pipe.Incr(ctx, rateKey)
	pipe.Expire(ctx, rateKey, 10*time.Minute)
	if _, err := pipe.Exec(ctx); err != nil {
		return err
	}
	if incr.Val() > 3 {
		return errors.New("too many requests; try later")
	}

	code := generateOTP()
	otpKey := fmt.Sprintf("otp:code:%s", phone)
	if err := s.Redis.Set(ctx, otpKey, code, 2*time.Minute).Err(); err != nil {
		return err
	}

	fmt.Printf("[OTP] phone=%s code=%s\n", phone, code)
	return nil
}

func (s *AuthService) VerifyOTP(phone, otp string) (string, error) {
	if len(phone) < 6 || len(otp) == 0 {
		return "", errors.New("invalid input")
	}

	ctx := context.Background()
	otpKey := fmt.Sprintf("otp:code:%s", phone)
	val, err := s.Redis.Get(ctx, otpKey).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return "", errors.New("invalid or expired otp")
		}
		return "", err
	}
	if val != otp {
		return "", errors.New("invalid or expired otp")
	}
	_ = s.Redis.Del(ctx, otpKey).Err()

	u, err := s.UserRepo.GetByPhone(phone)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			u = &models.User{PhoneNumber: phone}
			if err := s.UserRepo.Create(u); err != nil {
				return "", err
			}
		} else {
			return "", err
		}
	}

	token, err := s.issueJWT(u.ID.String(), u.PhoneNumber)
	if err != nil {
		return "", err
	}
	return token, nil
}

func (s *AuthService) issueJWT(userID, phone string) (string, error) {
	claims := jwt.MapClaims{
		"sub":   userID,
		"phone": phone,
		"iat":   time.Now().Unix(),
		"exp":   time.Now().Add(24 * time.Hour).Unix(),
		"iss":   "otp-auth-service",
	}
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return t.SignedString([]byte(s.JWTSecret))
}

func generateOTP() string {
	var b [8]byte
	_, _ = rand.Read(b[:])
	n := binary.BigEndian.Uint64(b[:]) % 1000000
	return fmt.Sprintf("%06d", n)
}
