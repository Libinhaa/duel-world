package auth

import "testing"

func TestValidateRegistrationInput(t *testing.T) {
	if err := ValidateRegistrationInput("YamiYugi", "yugi@duelworld.gg", "DarkMagician1!"); err != nil {
		t.Fatalf("expected valid input, got: %v", err)
	}
	cases := []struct {
		name, user, email, pass string
	}{
		{"short username", "ab", "a@b.co", "StrongPass1"},
		{"bad chars username", "<script>", "a@b.co", "StrongPass1"},
		{"bad email", "Kaiba", "not-an-email", "StrongPass1"},
		{"empty password", "Kaiba", "kaiba@kc.com", ""},
		{"short password", "Kaiba", "kaiba@kc.com", "1234567"},
	}
	for _, tc := range cases {
		if err := ValidateRegistrationInput(tc.user, tc.email, tc.pass); err == nil {
			t.Errorf("case %q: expected error, got nil", tc.name)
		}
	}
}
