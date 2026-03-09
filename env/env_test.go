package env

import (
	"os"
	"testing"
)

func TestEnvKey_GetValue(t *testing.T) {
	os.Setenv("TEST_KEY", "TEST_VALUE")
	defer os.Unsetenv("TEST_KEY")

	key := EnvKey("TEST_KEY")
	if key.GetValue() != "TEST_VALUE" {
		t.Errorf("expected 'TEST_VALUE', got '%s'", key.GetValue())
	}
}

func TestIsDevelopmentMode(t *testing.T) {
	// Case 1: Environment is development
	os.Setenv("ENV", "development")
	if !IsDevelopmentMode() {
		t.Errorf("expected IsDevelopmentMode() to be true, got false")
	}

	// Case 2: Environment is production
	os.Setenv("ENV", "production")
	if IsDevelopmentMode() {
		t.Errorf("expected IsDevelopmentMode() to be false, got true")
	}

	// Clean up
	os.Unsetenv("ENV")
}
