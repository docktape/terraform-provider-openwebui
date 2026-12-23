package client

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGetSetSystemModelConfigRoundTrip(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		switch r.Method {
		case http.MethodGet:
			if r.URL.Path != "/api/v1/system_model/config" {
				t.Errorf("expected GET /api/v1/system_model/config, got %s", r.URL.Path)
			}
		case http.MethodPost:
			if r.URL.Path != "/api/v1/system_model/config/update" {
				t.Errorf("expected POST /api/v1/system_model/config/update, got %s", r.URL.Path)
			}

			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatalf("failed to decode request body: %v", err)
			}
			// These fields are required, non-Optional strings on the backend's
			// SystemModelConfigForm. They must always be present, even when empty.
			for _, key := range []string{
				"TITLE_GENERATION_PROMPT_TEMPLATE",
				"IMAGE_PROMPT_GENERATION_PROMPT_TEMPLATE",
				"AUTOCOMPLETE_GENERATION_PROMPT_TEMPLATE",
				"TAGS_GENERATION_PROMPT_TEMPLATE",
				"FOLLOW_UP_GENERATION_PROMPT_TEMPLATE",
				"QUERY_GENERATION_PROMPT_TEMPLATE",
				"TOOLS_FUNCTION_CALLING_PROMPT_TEMPLATE",
			} {
				if _, ok := body[key]; !ok {
					t.Errorf("expected request body to contain key %q, got %v", key, body)
				}
			}
		default:
			t.Errorf("expected GET or POST, got %s", r.Method)
		}

		_, _ = w.Write([]byte(`{"SYSTEM_MODEL":"gpt-4o","SYSTEM_MODEL_EXTERNAL":null,"ENABLE_TITLE_GENERATION":true,"TITLE_GENERATION_PROMPT_TEMPLATE":"t","IMAGE_PROMPT_GENERATION_PROMPT_TEMPLATE":"i","ENABLE_AUTOCOMPLETE_GENERATION":true,"AUTOCOMPLETE_GENERATION_INPUT_MAX_LENGTH":100,"AUTOCOMPLETE_GENERATION_PROMPT_TEMPLATE":"a","TAGS_GENERATION_PROMPT_TEMPLATE":"tg","FOLLOW_UP_GENERATION_PROMPT_TEMPLATE":"f","ENABLE_FOLLOW_UP_GENERATION":true,"ENABLE_TAGS_GENERATION":true,"ENABLE_SEARCH_QUERY_GENERATION":true,"ENABLE_RETRIEVAL_QUERY_GENERATION":true,"QUERY_GENERATION_PROMPT_TEMPLATE":"q","TOOLS_FUNCTION_CALLING_PROMPT_TEMPLATE":"tf","ENABLE_VOICE_MODE_PROMPT":true,"VOICE_MODE_PROMPT_TEMPLATE":"v","TITLE_GENERATION_MODEL":"","FOLLOW_UP_GENERATION_MODEL":"","TAGS_GENERATION_MODEL":"","QUERY_GENERATION_MODEL":"","AUTOCOMPLETE_GENERATION_MODEL":""}`))
	}))
	t.Cleanup(server.Close)

	c, err := NewClient(server.URL, "test-token", false)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	got, err := c.GetSystemModelConfig(context.Background())
	if err != nil {
		t.Fatalf("GetSystemModelConfig: %v", err)
	}
	if got.SystemModel == nil || *got.SystemModel != "gpt-4o" {
		t.Fatalf("expected SystemModel=gpt-4o, got %v", got.SystemModel)
	}
	if !got.EnableTitleGeneration {
		t.Fatal("expected EnableTitleGeneration=true")
	}
	if got.AutocompleteGenerationPromptTemplate != "a" {
		t.Fatalf("expected AutocompleteGenerationPromptTemplate=a, got %q", got.AutocompleteGenerationPromptTemplate)
	}

	updated, err := c.SetSystemModelConfig(context.Background(), *got)
	if err != nil {
		t.Fatalf("SetSystemModelConfig: %v", err)
	}
	if updated.SystemModel == nil || *updated.SystemModel != "gpt-4o" {
		t.Fatalf("expected round-tripped SystemModel=gpt-4o, got %v", updated.SystemModel)
	}
}

func TestSystemModelConfigFormZeroValueSendsRequiredStrings(t *testing.T) {
	form := SystemModelConfigForm{}

	encoded, err := json.Marshal(form)
	if err != nil {
		t.Fatalf("json.Marshal: %v", err)
	}

	var fields map[string]json.RawMessage
	if err := json.Unmarshal(encoded, &fields); err != nil {
		t.Fatalf("json.Unmarshal of encoded form: %v", err)
	}
	for _, key := range []string{
		"TITLE_GENERATION_PROMPT_TEMPLATE",
		"IMAGE_PROMPT_GENERATION_PROMPT_TEMPLATE",
		"AUTOCOMPLETE_GENERATION_PROMPT_TEMPLATE",
		"TAGS_GENERATION_PROMPT_TEMPLATE",
		"FOLLOW_UP_GENERATION_PROMPT_TEMPLATE",
		"QUERY_GENERATION_PROMPT_TEMPLATE",
		"TOOLS_FUNCTION_CALLING_PROMPT_TEMPLATE",
	} {
		raw, ok := fields[key]
		if !ok {
			t.Fatalf("expected key %s to be present, got %s", key, encoded)
		}
		if string(raw) != `""` {
			t.Fatalf("expected %s to be the empty string, got %s", key, raw)
		}
	}
}
