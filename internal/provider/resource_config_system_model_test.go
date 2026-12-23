package provider

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/docktape/terraform-provider-openwebui/internal/client"
)

func TestSystemModelConfigFormModelRoundTrip(t *testing.T) {
	maxLength := int64(42)
	form := client.SystemModelConfigForm{
		SystemModel:                          strPtr("gpt-4o"),
		SystemModelParams:                    map[string]any{"temperature": 0.5},
		TitleGenerationModel:                 "small",
		TitleGenerationPromptTemplate:        "t",
		AutocompleteGenerationInputMaxLength: &maxLength,
	}

	model, diags := systemModelConfigModelFromForm(form)
	if diags.HasError() {
		t.Fatalf("systemModelConfigModelFromForm: %v", diags)
	}
	if model.SystemModel.ValueString() != "gpt-4o" {
		t.Fatalf("expected system_model=gpt-4o, got %s", model.SystemModel.ValueString())
	}
	if model.TitleGenerationModel.ValueString() != "small" {
		t.Fatalf("expected title_generation_model=small, got %s", model.TitleGenerationModel.ValueString())
	}
	if model.AutocompleteGenerationInputMaxLength.ValueInt64() != 42 {
		t.Fatalf("expected 42, got %d", model.AutocompleteGenerationInputMaxLength.ValueInt64())
	}
	if model.SystemModelParamsJSON.ValueString() != `{"temperature":0.5}` {
		t.Fatalf("unexpected system_model_params_json: %s", model.SystemModelParamsJSON.ValueString())
	}

	roundTripped, diags := systemModelConfigFormFromModel(model)
	if diags.HasError() {
		t.Fatalf("systemModelConfigFormFromModel: %v", diags)
	}
	if roundTripped.SystemModel == nil || *roundTripped.SystemModel != "gpt-4o" {
		t.Fatalf("round-trip lost SystemModel: %v", roundTripped.SystemModel)
	}
	if roundTripped.TitleGenerationModel != "small" {
		t.Fatalf("round-trip lost TitleGenerationModel: %q", roundTripped.TitleGenerationModel)
	}
	if roundTripped.AutocompleteGenerationInputMaxLength == nil || *roundTripped.AutocompleteGenerationInputMaxLength != 42 {
		t.Fatalf("round-trip lost AutocompleteGenerationInputMaxLength: %v", roundTripped.AutocompleteGenerationInputMaxLength)
	}
}

func TestTasksConfigRequiresSupportedServer(t *testing.T) {
	tests := []struct {
		version   string
		wantError bool
	}{
		{version: "0.13.5", wantError: false},
		{version: "0.14.0", wantError: true},
		{version: "0.14.2", wantError: true},
	}

	for _, tc := range tests {
		t.Run(tc.version, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{"version":"` + tc.version + `"}`))
			}))
			t.Cleanup(server.Close)

			c, err := client.NewClient(server.URL, "test-token", false)
			if err != nil {
				t.Fatalf("NewClient: %v", err)
			}

			r := &tasksConfigResource{client: c}
			diags := r.requireSupportedServer(context.Background())
			if diags.HasError() != tc.wantError {
				t.Fatalf("version %s: HasError = %v, want %v (%v)", tc.version, diags.HasError(), tc.wantError, diags)
			}
		})
	}
}
