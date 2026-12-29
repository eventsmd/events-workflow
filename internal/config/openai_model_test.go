package config

import "testing"

func TestLoad_OpenAIModel(t *testing.T) {
	t.Setenv("OPENAI_MODEL", "")
	if got := Load().OpenAIModel; got != "gpt-5.6-terra" {
		t.Errorf("default model = %q", got)
	}
	t.Setenv("OPENAI_MODEL", "other-model")
	if got := Load().OpenAIModel; got != "other-model" {
		t.Errorf("override = %q", got)
	}
}
