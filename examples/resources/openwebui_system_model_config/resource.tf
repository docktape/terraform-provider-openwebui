resource "openwebui_system_model_config" "example" {
  system_model                     = "gpt-4o-mini"
  enable_title_generation          = true
  title_generation_prompt_template = "Generate a concise 3-5 word title for this conversation."
  enable_tags_generation           = true
  enable_follow_up_generation      = true
}
