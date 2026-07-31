package service

import (
	"errors"

	"github.com/google/uuid"
	"github.com/osto-assignment/internal/repository"
	"github.com/pquerna/otp/totp"
)

type MFAService interface {
	GenerateSecret(username string) (string, error)
	VerifyToken(secret, token string) bool
	EnableMFA(userID uuid.UUID, secret, token string) error
	DisableMFA(userID uuid.UUID) error
}

type mfaService struct {
	userRepo repository.UserRepository
}

func NewMFAService(userRepo repository.UserRepository) MFAService {
	return &mfaService{userRepo: userRepo}
}

func (s *mfaService) GenerateSecret(username string) (string, error) {
	key, err := totp.Generate(totp.GenerateOpts{
		Issuer:      "OstoAssignment",
		AccountName: username,
	})
	if err != nil {
		return "", err
	}
	return key.Secret(), nil
}

func (s *mfaService) VerifyToken(secret, token string) bool {
	return totp.Validate(token, secret)
}

func (s *mfaService) EnableMFA(userID uuid.UUID, secret, token string) error {
	valid := s.VerifyToken(secret, token)
	if !valid {
		return errors.New("invalid TOTP token")
	}

	user, err := s.userRepo.FindByID(userID)
	if err != nil {
		return err
	}

	user.MFAEnabled = true
	user.TOTPSecret = &secret
	return s.userRepo.Update(user)
}

func (s *mfaService) DisableMFA(userID uuid.UUID) error {
	user, err := s.userRepo.FindByID(userID)
	if err != nil {
		return err
	}

	user.MFAEnabled = false
	user.TOTPSecret = nil
	return s.userRepo.Update(user)
}
