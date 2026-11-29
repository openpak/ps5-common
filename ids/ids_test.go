package ids

import "testing"

func TestAccountID(t *testing.T) {
	for _, s := range []string{"0", "1234567890123456789", "18446744073709551615"} {
		n, err := ParseAccountID(s)
		if err != nil || NewAccountID(n) != s {
			t.Fatal(s, err)
		}
	}
	for _, s := range []string{"", "01", "-1", "1a", "18446744073709551616", " 1"} {
		if _, err := ParseAccountID(s); err == nil {
			t.Fatalf("accepted %q", s)
		}
	}
}

func TestOnlineID(t *testing.T) {
	for _, s := range []string{"abc", "Ann_1-x", "abcdefghijklmnop"} {
		if err := ValidateOnlineID(s); err != nil {
			t.Fatal(s, err)
		}
	}
	for _, s := range []string{"ab", "abcdefghijklmnopq", "1abc", "a b!", "_abc", "ünï"} {
		if ValidateOnlineID(s) == nil {
			t.Fatalf("accepted %q", s)
		}
	}
	if NormalizeOnlineID("AnN") != "ann" {
		t.Fatal()
	}
}

func TestNpID(t *testing.T) {
	n, err := ParseNpID("Ann_1@np")
	if err != nil || n.String() != "Ann_1@np" {
		t.Fatal(n, err)
	}
	for _, s := range []string{"ann", "ann@", "a@np", "ann@a@b"} {
		if _, err := ParseNpID(s); err == nil {
			t.Fatalf("accepted %q", s)
		}
	}
}

func TestIsUUID(t *testing.T) {
	for _, s := range []string{"550e8400-e29b-41d4-a716-446655440000", "550E8400-E29B-41D4-A716-446655440000"} {
		if !IsUUID(s) {
			t.Fatalf("rejected %q", s)
		}
	}
	for _, s := range []string{"", "123456", "550e8400-e29b-41d4-a716-44665544000", "550e8400xe29b-41d4-a716-446655440000", "550e8400-e29b-41d4-a716-44665544000g"} {
		if IsUUID(s) {
			t.Fatalf("accepted %q", s)
		}
	}
}
