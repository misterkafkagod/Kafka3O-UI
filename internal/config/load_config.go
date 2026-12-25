package config

import (
	"errors"
	"fmt"
)

// Environment variables read by LoadConfig. Only addresses, origins and file paths: never secrets.
const (
	envListen        = "KAFKA3O_UI_LISTEN"
	envTLSListen     = "KAFKA3O_UI_TLS_LISTEN"
	envTLSCertFile   = "KAFKA3O_UI_TLS_CERT_FILE"
	envTLSKeyFile    = "KAFKA3O_UI_TLS_KEY_FILE"
	envConsoleOrigin = "KAFKA3O_UI_CONSOLE_ORIGIN"
	envConsoleCAFile = "KAFKA3O_UI_CONSOLE_CA_FILE"
	envPublicOrigins = "KAFKA3O_UI_PUBLIC_ORIGINS"
	envReactDir      = "KAFKA3O_UI_REACT_DIR"
	defaultListen    = "127.0.0.1:5173"
)

// LoadConfig reads and validates the console's configuration from the environment.
type LoadConfig interface {
	Execute(getenv func(string) string) (Config, error)
}

type loadConfig struct{}

// NewLoadConfig returns the environment-backed LoadConfig.
func NewLoadConfig() LoadConfig {
	return loadConfig{}
}

// Execute returns every problem at once; error texts name variables, not their values (apart from a listen
// address, which is not sensitive and helps the operator).
func (loadConfig) Execute(getenv func(string) string) (Config, error) {
	var problems []error
	var config Config

	plain := Listener{Address: getenv(envListen)}
	if plain.Address == "" {
		plain.Address = defaultListen
	}
	if err := ValidateListen(plain); err != nil {
		problems = append(problems, fmt.Errorf("%s: %w", envListen, err))
	}
	config.Listeners = append(config.Listeners, plain)

	secured := Listener{Address: getenv(envTLSListen), CertFile: getenv(envTLSCertFile), KeyFile: getenv(envTLSKeyFile)}
	if secured.Address != "" || secured.CertFile != "" || secured.KeyFile != "" {
		if secured.Address == "" || secured.CertFile == "" || secured.KeyFile == "" {
			problems = append(problems, fmt.Errorf("%s, %s and %s must be set together", envTLSListen, envTLSCertFile, envTLSKeyFile))
		} else if err := ValidateListen(secured); err != nil {
			problems = append(problems, fmt.Errorf("%s: %w", envTLSListen, err))
		}
		config.Listeners = append(config.Listeners, secured)
	}

	origin, err := ParseConsoleOrigin(getenv(envConsoleOrigin))
	if err != nil {
		problems = append(problems, fmt.Errorf("%s: %w", envConsoleOrigin, err))
	}
	config.ConsoleOrigin = origin

	if config.ConsoleCAFile = getenv(envConsoleCAFile); config.ConsoleCAFile == "" {
		problems = append(problems, fmt.Errorf("%s must name the Console's CA certificate file", envConsoleCAFile))
	}

	origins, err := ParsePublicOrigins(getenv(envPublicOrigins))
	if err != nil {
		problems = append(problems, fmt.Errorf("%s: %w", envPublicOrigins, err))
	}
	config.PublicOrigins = origins

	if config.ReactDir = getenv(envReactDir); config.ReactDir == "" {
		problems = append(problems, fmt.Errorf("%s must name the React build directory", envReactDir))
	}

	if len(problems) > 0 {
		return Config{}, errors.Join(problems...)
	}
	return config, nil
}
