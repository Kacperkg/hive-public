package domain

import (
	"strings"
	"testing"
)

func TestValidateRegistration(t *testing.T) {
	t.Parallel()
	valid := ValidateRegistration("Kacper", "Tester", "user@example.com", "correct-horse-battery")
	if len(valid) != 0 {
		t.Fatalf("expected valid registration, got %#v", valid)
	}
	invalid := ValidateRegistration("", "", "not-an-email", "short")
	for _, field := range []string{"firstName", "surname", "email", "password"} {
		if _, ok := invalid[field]; !ok {
			t.Errorf("expected %s validation error", field)
		}
	}
}

func TestValidateWorkoutEdgeCases(t *testing.T) {
	t.Parallel()
	errors := ValidateWorkout("Legs", []ExerciseInput{{Name: "Squat", SetCount: 21, TargetReps: 0, TargetWeightKg: -1}})
	for _, field := range []string{"exercises[0].setCount", "exercises[0].targetReps", "exercises[0].targetWeightKg"} {
		if _, ok := errors[field]; !ok {
			t.Errorf("expected %s validation error", field)
		}
	}
}

func TestValidateRegistrationMatchesBcryptByteLimit(t *testing.T) {
	t.Parallel()
	if errs := ValidateRegistration("Kacper", "Tester", "user@example.com", strings.Repeat("a", 72)); errs["password"] != "" {
		t.Fatalf("72 single-byte characters must be accepted, got %q", errs["password"])
	}
	if errs := ValidateRegistration("Kacper", "Tester", "user@example.com", strings.Repeat("a", 73)); errs["password"] != "must be 72 bytes or fewer" {
		t.Fatalf("73 characters: password error = %q", errs["password"])
	}
	// 40 two-byte characters are 80 bytes even though the string is 40 runes.
	if errs := ValidateRegistration("Kacper", "Tester", "user@example.com", strings.Repeat("é", 40)); errs["password"] != "must be 72 bytes or fewer" {
		t.Fatalf("80-byte accented password: password error = %q", errs["password"])
	}
}
