data "anthropic_model" "example" {
  model_id = "claude-sonnet-5-5"
}

# Warns on every plan and apply once the pinned model is deprecated, without
# stopping them. After retirement the API may stop serving the model: the read
# then fails with a 404 before the check runs.
check "model_is_active" {
  assert {
    condition     = data.anthropic_model.example.lifecycle_stage == "active"
    error_message = "${data.anthropic_model.example.id} is ${data.anthropic_model.example.lifecycle_stage}, retiring at ${coalesce(data.anthropic_model.example.retires_at, "a date not scheduled yet")}."
  }
}
