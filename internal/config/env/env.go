package env

import (
	"encoding/json"
	"fmt"
	"log/slog"
)

const hidden = "HIDDEN"

type EnvVar struct {
	value string
}

func (e EnvVar) Value() string {
	return e.value
}

func (e EnvVar) String() string {
	return hidden
}

func (e EnvVar) Format(f fmt.State, verb rune) {
	_, _ = f.Write([]byte(hidden))
}

func (e EnvVar) MarshalJSON() ([]byte, error) {
	return json.Marshal(hidden)
}

func (e EnvVar) LogValue() slog.Value {
	return slog.StringValue(hidden)
}
