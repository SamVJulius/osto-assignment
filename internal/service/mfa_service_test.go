package service

import (
	"testing"
	"time"

	"github.com/pquerna/otp/totp"
)

func TestMFAService_GenerateAndVerify(t *testing.T) {
	mfaSvc := NewMFAService(nil)

	secret, err := mfaSvc.GenerateSecret("testuser")
	if err != nil {
		t.Fatalf("GenerateSecret failed: %v", err)
	}

	if secret == "" {
		t.Fatal("GenerateSecret returned empty secret")
	}

	// Generate valid passcode for current time
	passcode, err := totp.GenerateCode(secret, time.Now())
	if err != nil {
		t.Fatalf("GenerateCode failed: %v", err)
	}

	if !mfaSvc.VerifyToken(secret, passcode) {
		t.Errorf("VerifyToken failed to verify valid TOTP token")
	}

	if mfaSvc.VerifyToken(secret, "000000") {
		t.Errorf("VerifyToken verified invalid TOTP token")
	}
}
