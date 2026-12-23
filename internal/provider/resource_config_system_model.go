package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/docktape/terraform-provider-openwebui/internal/client"
)

var _ resource.Resource = &systemModelConfigResource{}
var _ resource.ResourceWithConfigure = &systemModelConfigResource{}
var _ resource.ResourceWithImportState = &systemModelConfigResource{}

type systemModelConfigResource struct {
	client *client.Client
}

type systemModelConfigModel struct {
	ID                                   types.String `tfsdk:"id"`
	SystemModel                          types.String `tfsdk:"system_model"`
	SystemModelExternal                  types.String `tfsdk:"system_model_external"`
	SystemModelParamsJSON                types.String `tfsdk:"system_model_params_json"`
	TitleGenerationModel                 types.String `tfsdk:"title_generation_model"`
	FollowUpGenerationModel              types.String `tfsdk:"follow_up_generation_model"`
	TagsGenerationModel                  types.String `tfsdk:"tags_generation_model"`
	QueryGenerationModel                 types.String `tfsdk:"query_generation_model"`
	AutocompleteGenerationModel          types.String `tfsdk:"autocomplete_generation_model"`
	EnableTitleGeneration                types.Bool   `tfsdk:"enable_title_generation"`
	TitleGenerationPromptTemplate        types.String `tfsdk:"title_generation_prompt_template"`
	ImagePromptGenerationPromptTemplate  types.String `tfsdk:"image_prompt_generation_prompt_template"`
	EnableAutocompleteGeneration         types.Bool   `tfsdk:"enable_autocomplete_generation"`
	AutocompleteGenerationInputMaxLength types.Int64  `tfsdk:"autocomplete_generation_input_max_length"`
	AutocompleteGenerationPromptTemplate types.String `tfsdk:"autocomplete_generation_prompt_template"`
	TagsGenerationPromptTemplate         types.String `tfsdk:"tags_generation_prompt_template"`
	FollowUpGenerationPromptTemplate     types.String `tfsdk:"follow_up_generation_prompt_template"`
	EnableFollowUpGeneration             types.Bool   `tfsdk:"enable_follow_up_generation"`
	EnableTagsGeneration                 types.Bool   `tfsdk:"enable_tags_generation"`
	EnableSearchQueryGeneration          types.Bool   `tfsdk:"enable_search_query_generation"`
	EnableRetrievalQueryGeneration       types.Bool   `tfsdk:"enable_retrieval_query_generation"`
	QueryGenerationPromptTemplate        types.String `tfsdk:"query_generation_prompt_template"`
	ToolsFunctionCallingPromptTemplate   types.String `tfsdk:"tools_function_calling_prompt_template"`
	EnableVoiceModePrompt                types.Bool   `tfsdk:"enable_voice_mode_prompt"`
	VoiceModePromptTemplate              types.String `tfsdk:"voice_mode_prompt_template"`
}

func NewSystemModelConfigResource() resource.Resource {
	return &systemModelConfigResource{}
}

func (r *systemModelConfigResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_system_model_config"
}

func (r *systemModelConfigResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	str := func(desc string) schema.StringAttribute {
		return schema.StringAttribute{Optional: true, Computed: true, Description: desc, MarkdownDescription: desc, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}}
	}
	b := func(desc string) schema.BoolAttribute {
		return schema.BoolAttribute{Optional: true, Computed: true, Description: desc, MarkdownDescription: desc, PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()}}
	}
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages Open WebUI v0.14.0+ system-model generation settings (titles, tags, follow-ups, search/retrieval queries, autocomplete, voice mode). This is a singleton resource.\n\n" +
			"~> Requires Open WebUI v0.14.0 or later. On older servers use `openwebui_tasks_config`.\n\n" +
			"~> This resource does a full-object update: any attribute not explicitly set in your configuration will be reset to its zero value (false/0/empty string) on every apply. Because prompt-template attributes are written verbatim, omitting them blanks the corresponding prompt on the server — set every template you rely on explicitly.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				Description:         "Singleton identifier.",
				MarkdownDescription: "Singleton identifier.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"system_model":                             str("Model ID used for internal generation tasks (title, tags, etc.) when not using the chat model."),
			"system_model_external":                    str("Model ID used for internal generation tasks when the chat backend is an external API."),
			"system_model_params_json":                 str("Optional JSON object of parameters applied to the system model. e.g. `jsonencode({ temperature = 0.5 })`."),
			"title_generation_model":                   str("Model ID used for title generation, overriding the system model."),
			"follow_up_generation_model":               str("Model ID used for follow-up generation, overriding the system model."),
			"tags_generation_model":                    str("Model ID used for tags generation, overriding the system model."),
			"query_generation_model":                   str("Model ID used for search/retrieval query generation, overriding the system model."),
			"autocomplete_generation_model":            str("Model ID used for autocomplete generation, overriding the system model."),
			"enable_title_generation":                  b("Whether chat titles are auto-generated."),
			"title_generation_prompt_template":         str("Prompt template used to generate chat titles."),
			"image_prompt_generation_prompt_template":  str("Prompt template used to generate image-generation prompts."),
			"enable_autocomplete_generation":           b("Whether inline autocomplete suggestions are generated."),
			"autocomplete_generation_input_max_length": schema.Int64Attribute{Optional: true, Computed: true, Description: "Maximum input length considered for autocomplete generation.", MarkdownDescription: "Maximum input length considered for autocomplete generation.", PlanModifiers: []planmodifier.Int64{int64planmodifier.UseStateForUnknown()}},
			"autocomplete_generation_prompt_template":  str("Prompt template used for autocomplete generation. Always sent on write, including as an empty string when unset."),
			"tags_generation_prompt_template":          str("Prompt template used to generate chat tags."),
			"follow_up_generation_prompt_template":     str("Prompt template used to generate follow-up suggestions."),
			"enable_follow_up_generation":              b("Whether follow-up suggestions are generated."),
			"enable_tags_generation":                   b("Whether chat tags are auto-generated."),
			"enable_search_query_generation":           b("Whether web-search queries are auto-generated from chat context."),
			"enable_retrieval_query_generation":        b("Whether knowledge-retrieval queries are auto-generated from chat context."),
			"query_generation_prompt_template":         str("Prompt template used for search/retrieval query generation."),
			"tools_function_calling_prompt_template":   str("Prompt template used for tools function-calling generation."),
			"enable_voice_mode_prompt":                 b("Whether a dedicated voice-mode system prompt is used."),
			"voice_mode_prompt_template":               str("Prompt template used in voice mode."),
		},
	}
}

func (r *systemModelConfigResource) Configure(_ context.Context, req resource.ConfigureRequest, _ *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	if c, ok := req.ProviderData.(*client.Client); ok {
		r.client = c
	}
}

func (r *systemModelConfigResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	if r.client == nil {
		resp.Diagnostics.AddError("Unconfigured API client", "Expected provider to configure the Open WebUI client before managing system-model config.")
		return
	}

	var plan systemModelConfigModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	state, diags := applySystemModelConfig(ctx, r.client, plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *systemModelConfigResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	if r.client == nil {
		resp.Diagnostics.AddError("Unconfigured API client", "Expected provider to configure the Open WebUI client before managing system-model config.")
		return
	}

	var plan systemModelConfigModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	state, diags := applySystemModelConfig(ctx, r.client, plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func applySystemModelConfig(ctx context.Context, apiClient *client.Client, plan systemModelConfigModel) (systemModelConfigModel, diag.Diagnostics) {
	var diags diag.Diagnostics

	form, formDiags := systemModelConfigFormFromModel(plan)
	diags.Append(formDiags...)
	if diags.HasError() {
		return systemModelConfigModel{}, diags
	}

	updated, err := apiClient.SetSystemModelConfig(ctx, form)
	if err != nil {
		diags.AddError("Update system-model config failed", err.Error())
		return systemModelConfigModel{}, diags
	}

	state, stateDiags := systemModelConfigModelFromForm(*updated)
	diags.Append(stateDiags...)
	return state, diags
}

func (r *systemModelConfigResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	if r.client == nil {
		resp.Diagnostics.AddError("Unconfigured API client", "Expected provider to configure the Open WebUI client before managing system-model config.")
		return
	}

	current, err := r.client.GetSystemModelConfig(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Read system-model config failed", err.Error())
		return
	}

	state, diags := systemModelConfigModelFromForm(*current)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *systemModelConfigResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	if r.client == nil {
		resp.Diagnostics.AddError("Unconfigured API client", "Expected provider to configure the Open WebUI client before managing system-model config.")
		return
	}
	// Singleton config: destroying the resource leaves the remote config untouched.
}

func (r *systemModelConfigResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func systemModelConfigFormFromModel(m systemModelConfigModel) (client.SystemModelConfigForm, diag.Diagnostics) {
	var diags diag.Diagnostics

	params := decodeOptionalJSON(m.SystemModelParamsJSON, path.Root("system_model_params_json"), &diags)

	return client.SystemModelConfigForm{
		SystemModel:                          stringPtr(m.SystemModel),
		SystemModelExternal:                  stringPtr(m.SystemModelExternal),
		SystemModelParams:                    params,
		TitleGenerationModel:                 m.TitleGenerationModel.ValueString(),
		FollowUpGenerationModel:              m.FollowUpGenerationModel.ValueString(),
		TagsGenerationModel:                  m.TagsGenerationModel.ValueString(),
		QueryGenerationModel:                 m.QueryGenerationModel.ValueString(),
		AutocompleteGenerationModel:          m.AutocompleteGenerationModel.ValueString(),
		EnableTitleGeneration:                m.EnableTitleGeneration.ValueBool(),
		TitleGenerationPromptTemplate:        m.TitleGenerationPromptTemplate.ValueString(),
		ImagePromptGenerationPromptTemplate:  m.ImagePromptGenerationPromptTemplate.ValueString(),
		EnableAutocompleteGeneration:         m.EnableAutocompleteGeneration.ValueBool(),
		AutocompleteGenerationInputMaxLength: int64Ptr(m.AutocompleteGenerationInputMaxLength),
		AutocompleteGenerationPromptTemplate: m.AutocompleteGenerationPromptTemplate.ValueString(),
		TagsGenerationPromptTemplate:         m.TagsGenerationPromptTemplate.ValueString(),
		FollowUpGenerationPromptTemplate:     m.FollowUpGenerationPromptTemplate.ValueString(),
		EnableFollowUpGeneration:             m.EnableFollowUpGeneration.ValueBool(),
		EnableTagsGeneration:                 m.EnableTagsGeneration.ValueBool(),
		EnableSearchQueryGeneration:          m.EnableSearchQueryGeneration.ValueBool(),
		EnableRetrievalQueryGeneration:       m.EnableRetrievalQueryGeneration.ValueBool(),
		QueryGenerationPromptTemplate:        m.QueryGenerationPromptTemplate.ValueString(),
		ToolsFunctionCallingPromptTemplate:   m.ToolsFunctionCallingPromptTemplate.ValueString(),
		EnableVoiceModePrompt:                m.EnableVoiceModePrompt.ValueBool(),
		VoiceModePromptTemplate:              stringPtr(m.VoiceModePromptTemplate),
	}, diags
}

func systemModelConfigModelFromForm(f client.SystemModelConfigForm) (systemModelConfigModel, diag.Diagnostics) {
	var diags diag.Diagnostics

	paramsJSON, err := encodeOptionalJSON(f.SystemModelParams)
	if err != nil {
		diags.AddError("Serialize system_model_params_json", err.Error())
	}

	return systemModelConfigModel{
		ID:                                   types.StringValue("system_model"),
		SystemModel:                          stringValueOrNull(f.SystemModel),
		SystemModelExternal:                  stringValueOrNull(f.SystemModelExternal),
		SystemModelParamsJSON:                paramsJSON,
		TitleGenerationModel:                 types.StringValue(f.TitleGenerationModel),
		FollowUpGenerationModel:              types.StringValue(f.FollowUpGenerationModel),
		TagsGenerationModel:                  types.StringValue(f.TagsGenerationModel),
		QueryGenerationModel:                 types.StringValue(f.QueryGenerationModel),
		AutocompleteGenerationModel:          types.StringValue(f.AutocompleteGenerationModel),
		EnableTitleGeneration:                types.BoolValue(f.EnableTitleGeneration),
		TitleGenerationPromptTemplate:        types.StringValue(f.TitleGenerationPromptTemplate),
		ImagePromptGenerationPromptTemplate:  types.StringValue(f.ImagePromptGenerationPromptTemplate),
		EnableAutocompleteGeneration:         types.BoolValue(f.EnableAutocompleteGeneration),
		AutocompleteGenerationInputMaxLength: int64ValueOrNull(f.AutocompleteGenerationInputMaxLength),
		AutocompleteGenerationPromptTemplate: types.StringValue(f.AutocompleteGenerationPromptTemplate),
		TagsGenerationPromptTemplate:         types.StringValue(f.TagsGenerationPromptTemplate),
		FollowUpGenerationPromptTemplate:     types.StringValue(f.FollowUpGenerationPromptTemplate),
		EnableFollowUpGeneration:             types.BoolValue(f.EnableFollowUpGeneration),
		EnableTagsGeneration:                 types.BoolValue(f.EnableTagsGeneration),
		EnableSearchQueryGeneration:          types.BoolValue(f.EnableSearchQueryGeneration),
		EnableRetrievalQueryGeneration:       types.BoolValue(f.EnableRetrievalQueryGeneration),
		QueryGenerationPromptTemplate:        types.StringValue(f.QueryGenerationPromptTemplate),
		ToolsFunctionCallingPromptTemplate:   types.StringValue(f.ToolsFunctionCallingPromptTemplate),
		EnableVoiceModePrompt:                types.BoolValue(f.EnableVoiceModePrompt),
		VoiceModePromptTemplate:              stringValueOrNull(f.VoiceModePromptTemplate),
	}, diags
}
