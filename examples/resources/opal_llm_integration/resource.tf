resource "opal_llm_integration" "my_llmintegration" {
  api_key = "...my_api_key..."
  gateway = {
    base_url = "...my_base_url..."
    headers = [
      {
        name  = "...my_name..."
        value = "...my_value..."
      }
    ]
  }
  type = "LLM_GATEWAY"
}