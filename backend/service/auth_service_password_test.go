package service

import "testing"

func TestValidatePasswordPolicy(t *testing.T) {
	tests := []struct {
		name     string
		password string
		valid    bool
	}{
		{name: "cumple la política", password: "Acceso#2026", valid: true},
		{name: "demasiado corta", password: "A1!corta", valid: false},
		{name: "sin mayúscula", password: "acceso#2026", valid: false},
		{name: "sin número", password: "Acceso#clave", valid: false},
		{name: "sin carácter especial", password: "Acceso2026", valid: false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := validatePassword(test.password)
			if (err == nil) != test.valid {
				t.Fatalf("validatePassword(%q) error = %v, valid = %v", test.password, err, test.valid)
			}
		})
	}
}
