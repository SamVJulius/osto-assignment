package service

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/osto-assignment/internal/config"
	"github.com/osto-assignment/internal/models"
	"github.com/osto-assignment/internal/repository"
)

var (
	ErrUsernameTaken    = errors.New("username is already taken")
	ErrInvalidCredentials = errors.New("invalid username or password")
	ErrAccountLocked    = errors.New("account is locked due to multiple failed login attempts")
	ErrMFAAuthRequired  = errors.New("MFA is enabled, TOTP token required")
)

type AuthService interface {
	Register(username, password string) (*models.User, error)
	Login(username, password, totpCode string) (*models.Session, error)
	Logout(sessionToken string) error
	ValidateSession(sessionToken string) (*models.User, error)
}

type authService struct {
	userRepo    repository.UserRepository
	sessionRepo repository.SessionRepository
	mfaService  MFAService
	cfg         *config.Config
}

func NewAuthService(
	userRepo repository.UserRepository,
	sessionRepo repository.SessionRepository,
	mfaService MFAService,
	cfg *config.Config,
) AuthService {
	return &authService{
		userRepo:    userRepo,
		sessionRepo: sessionRepo,
		mfaService:  mfaService,
		cfg:         cfg,
	}
}

func (s *authService) Register(username, password string) (*models.User, error) {
	if err := validatePassword(password); err != nil {
		return nil, err
	}

	existingUser, err := s.userRepo.FindByUsername(username)
	if err != nil && !errors.Is(err, repository.ErrUserNotFound) {
		return nil, err
	}
	if existingUser != nil {
		return nil, ErrUsernameTaken
	}

	hash, err := hashPassword(password)
	if err != nil {
		return nil, err
	}

	user := &models.User{
		ID:           uuid.New(),
		Username:     username,
		PasswordHash: hash,
	}

	if err := s.userRepo.Create(user); err != nil {
		return nil, err
	}

	return user, nil
}

func (s *authService) Login(username, password, totpCode string) (*models.Session, error) {
	user, err := s.userRepo.FindByUsername(username)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			return nil, ErrInvalidCredentials
		}
		return nil, err
	}

	if user.LockedUntil != nil && user.LockedUntil.After(time.Now()) {
		return nil, fmt.Errorf("%w. Try again after %s", ErrAccountLocked, user.LockedUntil.Format(time.RFC1123))
	}

	if !checkPasswordHash(password, user.PasswordHash) {
		user.FailedAttempts++
		if user.FailedAttempts >= s.cfg.MaxLoginAttempts {
			lockTime := time.Now().Add(s.cfg.LockoutDuration)
			user.LockedUntil = &lockTime
		}
		s.userRepo.Update(user)
		return nil, ErrInvalidCredentials
	}

	if user.MFAEnabled {
		if totpCode == "" {
			return nil, ErrMFAAuthRequired
		}
		valid := s.mfaService.VerifyToken(*user.TOTPSecret, totpCode)
		if !valid {
			return nil, errors.New("invalid TOTP token")
		}
	}

	// Successful login
	user.FailedAttempts = 0
	user.LockedUntil = nil
	now := time.Now()
	user.LastLogin = &now
	s.userRepo.Update(user)

	// Invalidate previous sessions
	s.sessionRepo.DeleteByUserID(user.ID)

	// Create new session
	tokenBytes := make([]byte, 32)
	rand.Read(tokenBytes)
	sessionToken := hex.EncodeToString(tokenBytes)

	session := &models.Session{
		ID:           uuid.New(),
		UserID:       user.ID,
		SessionToken: sessionToken,
		ExpiresAt:    time.Now().Add(s.cfg.SessionTimeout),
	}

	if err := s.sessionRepo.Create(session); err != nil {
		return nil, err
	}

	return session, nil
}

func (s *authService) Logout(sessionToken string) error {
	return s.sessionRepo.DeleteByToken(sessionToken)
}

func (s *authService) ValidateSession(sessionToken string) (*models.User, error) {
	session, err := s.sessionRepo.FindByToken(sessionToken)
	if err != nil {
		return nil, err
	}

	if session.ExpiresAt.Before(time.Now()) {
		s.sessionRepo.DeleteByToken(sessionToken)
		return nil, errors.New("session expired")
	}

	user, err := s.userRepo.FindByID(session.UserID)
	if err != nil {
		return nil, err
	}

	return user, nil
}
