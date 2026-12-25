package config

import (
	"strings"
	"testing"
)

func fakeEnv(values map[string]string) func(string) string {
	return func(key string) string { return values[key] }
}

func required() map[string]string {
	return map[string]string{
		"KAFKA3O_UI_CONSOLE_ORIGIN":  "https://127.0.0.1:8443",
		"KAFKA3O_UI_CONSOLE_CA_FILE": "/run/pki-ca/ca.crt",
		"KAFKA3O_UI_REACT_DIR":       "/srv/kafka3o-ui",
	}
}

func TestLoadConfigAppliesTheLoopbackDefault(t *testing.T) {
	config, err := NewLoadConfig().Execute(fakeEnv(required()))
	if err != nil {
		t.Fatal(err)
	}
	if len(config.Listeners) != 1 || config.Listeners[0] != (Listener{Address: "127.0.0.1:5173"}) ||
		config.ConsoleOrigin.String() != "https://127.0.0.1:8443" || config.ConsoleCAFile != "/run/pki-ca/ca.crt" ||
		config.ReactDir != "/srv/kafka3o-ui" || config.PublicOrigins["localhost:5173"] != "http://localhost:5173" {
		t.Fatalf("config = %+v", config)
	}
}

func TestLoadConfigReadsTheTLSListenerAndPublicOrigins(t *testing.T) {
	env := required()
	env["KAFKA3O_UI_TLS_LISTEN"] = ":5443"
	env["KAFKA3O_UI_TLS_CERT_FILE"] = "/run/ui-tls/tls.crt"
	env["KAFKA3O_UI_TLS_KEY_FILE"] = "/run/ui-tls/tls.key"
	env["KAFKA3O_UI_PUBLIC_ORIGINS"] = "https://kafka.example.org"
	config, err := NewLoadConfig().Execute(fakeEnv(env))
	if err != nil {
		t.Fatal(err)
	}
	want := Listener{Address: ":5443", CertFile: "/run/ui-tls/tls.crt", KeyFile: "/run/ui-tls/tls.key"}
	if len(config.Listeners) != 2 || config.Listeners[1] != want || config.PublicOrigins["kafka.example.org"] != "https://kafka.example.org" {
		t.Fatalf("config = %+v", config)
	}
}

func TestLoadConfigReportsEveryMissingValueAtOnce(t *testing.T) {
	_, err := NewLoadConfig().Execute(fakeEnv(map[string]string{"KAFKA3O_UI_TLS_LISTEN": ":5443"}))
	if err == nil {
		t.Fatal("an empty environment was accepted")
	}
	for _, name := range []string{"KAFKA3O_UI_CONSOLE_ORIGIN", "KAFKA3O_UI_CONSOLE_CA_FILE", "KAFKA3O_UI_REACT_DIR", "KAFKA3O_UI_TLS_CERT_FILE"} {
		if !strings.Contains(err.Error(), name) {
			t.Fatalf("error does not name %s: %v", name, err)
		}
	}
}

func TestLoadConfigErrorsDoNotRepeatValues(t *testing.T) {
	env := map[string]string{
		"KAFKA3O_UI_LISTEN":          ":5173",
		"KAFKA3O_UI_CONSOLE_ORIGIN":  "http://secret-host-value:8443",
		"KAFKA3O_UI_CONSOLE_CA_FILE": "/run/pki-ca/ca.crt",
		"KAFKA3O_UI_PUBLIC_ORIGINS":  "http://other-secret-value",
		"KAFKA3O_UI_REACT_DIR":       "/srv/kafka3o-ui",
	}
	_, err := NewLoadConfig().Execute(fakeEnv(env))
	if err == nil {
		t.Fatal("invalid values were accepted")
	}
	for _, value := range []string{"secret-host-value", "other-secret-value", "/run/pki-ca"} {
		if strings.Contains(err.Error(), value) {
			t.Fatalf("error repeats %q: %v", value, err)
		}
	}
	if !strings.Contains(err.Error(), "KAFKA3O_UI_LISTEN") {
		t.Fatalf("error does not name the listen variable: %v", err)
	}
}
