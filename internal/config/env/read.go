package env

import (
	stderrors "errors"
	"os"

	"github.com/go-errors/errors"
)

var ErrUnsetEnvVar = stderrors.New("environment variable is not set")

func ReadEnvVar(name string) (EnvVar, error) {
	value := os.Getenv(name)
	if value == "" {
		return EnvVar{}, errors.Errorf("%s: %w", name, ErrUnsetEnvVar)
	}
	return EnvVar{value: value}, nil
}

func ReadOptionalEnvVar(name string) EnvVar {
	return EnvVar{value: os.Getenv(name)}
}
