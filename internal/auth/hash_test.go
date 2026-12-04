package auth

import "testing"

func TestCleanInput(t *testing.T) {
	// test check is true
	hash, err := HashPassword("12345")
	if err != nil {
		t.Fatalf("%v", err.Error())
	}
	expected, err := CheckPasswordHash("12345", hash)
	if err != nil {
		t.Fatalf("%v", err.Error())
	}
	if expected != true {
		t.Errorf("Expected: %v Got: %v", expected, false)
	}

	// test check is false
	hash, err = HashPassword("12345")
	if err != nil {
		t.Fatalf("%v", err.Error())
	}
	expected, err = CheckPasswordHash("54321", hash)
	if err != nil {
		t.Fatalf("%v", err.Error())
	}
	if expected != false {
		t.Errorf("Expected: %v Got: %v", expected, true)
	}
}
