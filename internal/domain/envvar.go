package domain

import "time"

type EnvVar struct {
	ID             string    `json:"id"`
	ProjectID      string    `json:"project_id"`
	Key            string    `json:"key"`
	EncryptedValue []byte    `json:"-"`
	Nonce          []byte    `json:"-"`
	IsBuildArg     bool      `json:"is_build_arg"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// EnvVarEntry используется для API-ответов (без значений) и для передачи в контейнер (с значениями).
type EnvVarEntry struct {
	Key        string `json:"key"`
	Value      string `json:"value,omitempty"`
	IsBuildArg bool   `json:"is_build_arg"`
}
