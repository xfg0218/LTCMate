package auth

import "testing"

func TestValidatePasswordPolicy(t *testing.T) {
	tests := []struct {
		name    string
		pwd     string
		wantErr bool
	}{
		{"valid password", "Abcdef1g", false},
		{"valid complex", "MyP@ssw0rd!", false},
		{"too short", "Ab1", true},
		{"no uppercase", "abcdef1g", true},
		{"no lowercase", "ABCDEF1G", true},
		{"no digit", "Abcdefgh", true},
		{"empty", "", true},
		{"exactly 8 valid", "Abcdef1!", false},
		{"exactly 7 invalid", "Abcdef1", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidatePasswordPolicy(tt.pwd)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidatePasswordPolicy(%q) error = %v, wantErr = %v", tt.pwd, err, tt.wantErr)
			}
		})
	}
}
