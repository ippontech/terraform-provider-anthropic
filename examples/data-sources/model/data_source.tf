data "anthropic_model" "example" {
  model_id = "claude-sonnet-5-5"
}

output "model" {
  description = "Information about the retrieved Anthropic model."
  value       = data.anthropic_model.example
}
