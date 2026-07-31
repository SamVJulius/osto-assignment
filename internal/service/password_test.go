package service

import (
	"testing"
)

func TestValidatePassword(t *testing.T) {
	tests := []struct {
		name     string
		password string
		wantErr  bool
	}{
		{"Valid password", "SecureP@ss123", false},
		{"Too short", "Short1!", true},
		{"Missing uppercase", "securep@ss123", true},
		{"Missing lowercase", "SECUREP@SS123", true},
		{"Missing number", "SecureP@ssword", true},
		{"Missing special char", "SecurePass1234", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validatePassword(tt.password)
			if (err != nil) != tt.wantErr {
				t.Errorf("validatePassword() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestPasswordHashing(t *testing.T) {
	password := "SecureP@ss123"
	hash, err := hashPassword(password)
	if err != nil {
		t.Fatalf("hashPassword failed: %v", err)
	}

	if !checkPasswordHash(password, hash) {
		t.Errorf("checkPasswordHash failed to verify correct password")
	}

	if checkPasswordHash("WrongP@ss123", hash) {
		t.Errorf("checkPasswordHash verified wrong password")
	}
}
