package config

import "testing"

func env(m map[string]string) func(string) string { return func(k string) string { return m[k] } }

func TestDefaults(t *testing.T) {
	c, err := Load(env(nil))
	if err != nil {
		t.Fatal(err)
	}
	if c.Addr != ":8080" || c.LogLevel != "info" || c.CoreURL != "" {
		t.Fatalf("%+v", c)
	}
}

func TestOverrides(t *testing.T) {
	c, err := Load(env(map[string]string{"PS5_ADDR": "127.0.0.1:9", "PS5_LOG_LEVEL": "DEBUG",
		"PS5_PUBLIC_URL": "https://x.example/", "PS5_ACCOUNT_CORE_URL": "http://c:7000", "PS5_ACCOUNT_CORE_TOKEN": "k"}))
	if err != nil {
		t.Fatal(err)
	}
	if c.Addr != "127.0.0.1:9" || c.LogLevel != "debug" || c.PublicURL != "https://x.example" || c.CoreToken != "k" {
		t.Fatalf("%+v", c)
	}
}

func TestRejects(t *testing.T) {
	for _, m := range []map[string]string{
		{"PS5_LOG_LEVEL": "loud"}, {"PS5_ACCOUNT_CORE_URL": "http://c"}, {"PS5_ACCOUNT_CORE_TOKEN": "k"},
		{"PS5_PUBLIC_URL": "ftp://x"}, {"PS5_TOKEN_KEY": "short"},
	} {
		if _, err := Load(env(m)); err == nil {
			t.Fatalf("accepted %v", m)
		}
	}
}

func TestDevMemory(t *testing.T) {
	if DevMemory(env(nil)) || DevMemory(env(map[string]string{"PS5_DEV_MEMORY": "0"})) {
		t.Fatal("dev memory on by default")
	}
	if !DevMemory(env(map[string]string{"PS5_DEV_MEMORY": "1"})) {
		t.Fatal("PS5_DEV_MEMORY=1 ignored")
	}
}
