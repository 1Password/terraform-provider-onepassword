package model

// EnvironmentSecret represents a secret from a 1Password Environment.
type EnvironmentSecret struct {
	Name      string
	Value     string
	Concealed bool
}
