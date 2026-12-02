package crypto

import "testing"

func TestEncryptDecrypt(t *testing.T) {
	const key = "unit-test-key"
	const plaintext = "sk-1234567890abcdef"

	encrypted, err := Encrypt(key, plaintext)
	if err != nil {
		t.Fatalf("Encrypt: %v", err)
	}
	if encrypted == plaintext {
		t.Fatal("ciphertext should not equal plaintext")
	}

	decrypted, err := Decrypt(key, encrypted)
	if err != nil {
		t.Fatalf("Decrypt: %v", err)
	}
	if decrypted != plaintext {
		t.Fatalf("decrypted = %q, want %q", decrypted, plaintext)
	}

	if _, err := Decrypt("wrong-key", encrypted); err == nil {
		t.Fatal("expected decryption with wrong key to fail")
	}
}

func TestMask(t *testing.T) {
	cases := map[string]string{
		"":                     "",
		"short":                "****",
		"sk-test-abcdefgh1234": "sk-t****1234",
	}
	for input, want := range cases {
		if got := Mask(input); got != want {
			t.Fatalf("Mask(%q) = %q, want %q", input, got, want)
		}
	}
}
