resource "opal_llm_settings" "my_llmsettings" {
  bedrock_region = "us-east-1"
  llm_provider   = "LLM_GATEWAY"
}