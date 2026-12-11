---
page_title: "anthropic_deployment Resource - anthropic"
subcategory: "Managed Agents"
description: |-
  Manages a scheduled deployment (beta): a configured instance of an agent bound to an environment, credentials, initial events, and an optional cron schedule.
---

# anthropic_deployment (Resource)

Manages a scheduled deployment (beta): a configured instance of an agent that binds it to an environment, credentials, initial events, and an optional cron schedule so it can run autonomously. There is no hard-delete endpoint for deployments: destroying this resource always archives it.

`initial_events`, `resources`, and `budget` accept raw JSON matching the API's own request shape, since Terraform-native modeling of their deeply nested unions would dwarf the rest of this schema.

On [Claude Platform on AWS](https://platform.claude.com/docs/en/build-with-claude/claude-platform-on-aws), each run creates its session as an IAM role in your AWS account: set `execution_identity` to an `aws_role` on the `anthropic_agent` first, or creating the deployment returns a 400 error. The Execution identity section of the `anthropic_agent` resource lists the role's trust policy and permissions.

> **API**: `POST/GET/POST/POST/POST/POST /v1/deployments[/{id}][/pause|/unpause|/archive]` (Managed Agents API).
> **Auth**: Standard API key (`api_key` / `ANTHROPIC_API_KEY`).
> **Beta header**: `anthropic-beta: managed-agents-2026-04-01`.
> **Cost**: Free for management; sessions triggered by the deployment are billed as usual.

## Example Usage

```hcl
# Agent and environment the deployment binds together.
resource "anthropic_agent" "assistant" {
  model = "claude-sonnet-4-6"
  name  = "Deployment Example Agent"
}

resource "anthropic_environment" "sessions" {
  name = "deployment-example-environment"
}

# Minimal deployment: no schedule, runs only when triggered manually.
resource "anthropic_deployment" "minimal" {
  name           = "minimal-deployment"
  agent_id       = anthropic_agent.assistant.id
  environment_id = anthropic_environment.sessions.id
  initial_events = jsonencode([
    {
      type = "user.message"
      content = [
        {
          type = "text"
          text = "Summarize the latest activity."
        }
      ]
    }
  ])
}

# Scheduled deployment with metadata and a spend budget.
resource "anthropic_deployment" "scheduled" {
  name           = "scheduled-deployment"
  description    = "Runs every weekday morning"
  agent_id       = anthropic_agent.assistant.id
  environment_id = anthropic_environment.sessions.id

  initial_events = jsonencode([
    {
      type = "user.message"
      content = [
        {
          type = "text"
          text = "Run the daily report."
        }
      ]
    }
  ])

  schedule = {
    expression = "0 9 * * 1-5"
    timezone   = "UTC"
  }

  budget = jsonencode({
    max_list_cost = {
      amount   = "2500"
      currency = "USD"
    }
    type = "limit"
  })

  metadata = {
    team = "platform"
  }
}

output "deployment_id" {
  description = "ID of the minimal deployment."
  value       = anthropic_deployment.minimal.id
}

output "deployment_status" {
  description = "Lifecycle status of the minimal deployment."
  value       = anthropic_deployment.minimal.status
}
```

## GitHub repositories

Every `github_repository` entry of `resources` needs a GitHub token, public repositories included: the API rejects one sent without a token with a 400, on create and on every update. Do not put it in `resources` as `authorization_token`: `resources` is not sensitive, so the token would appear in plan output and in saved plan files and state. The provider rejects that configuration. Set the token in the write-only `repository_authorization_tokens_wo` map instead, keyed by the repository `url` exactly as written in `resources`. Terraform never stores it in the plan or the state, and the API never returns it. Write-only arguments require Terraform 1.11 or later.

```terraform
variable "github_token" {
  description = "GitHub token used to clone the repository."
  type        = string
  ephemeral   = true
  sensitive   = true
}

resource "anthropic_deployment" "repository" {
  name           = "repository-deployment"
  agent_id       = anthropic_agent.assistant.id
  environment_id = anthropic_environment.sessions.id
  initial_events = jsonencode([
    { type = "user.message", content = [{ type = "text", text = "Review the open pull requests." }] }
  ])

  resources = jsonencode([
    { type = "github_repository", url = "https://github.com/example-org/private-repo" }
  ])

  repository_authorization_tokens_wo = {
    "https://github.com/example-org/private-repo" = var.github_token
  }
  repository_authorization_tokens_wo_version = 1
}
```

Declare the variable that carries the token `ephemeral`, as above (Terraform 1.10 or later), or read the token from an ephemeral resource. Terraform saves the value of a non-ephemeral root variable in the plan file (`terraform plan -out`), whatever argument it feeds, so the write-only argument alone does not keep the token out of that file.

Terraform cannot detect a change to a write-only value: increment `repository_authorization_tokens_wo_version` to send a new token. Like any update, a rotation also re-pins the deployment to the latest version of its agent (see `agent_id`).

The provider sends the tokens with every update, since each update resends `resources` and the API requires the tokens there. Keep a token in the configuration for each repository: a plan that creates or updates the deployment fails on a `github_repository` without one (at apply, when `resources` is only known then), and a token value that is null or empty is always rejected. This also applies after `terraform import`: set the tokens before the first update. A plan without a change, a refresh and a destroy send no `resources`, so they work without the tokens.

Error messages never show a key of `repository_authorization_tokens_wo`, since the map is sensitive: a key that matches no repository is reported by count, next to the repository URLs found in `resources`.

## Claude Platform on AWS

The gateway serves `/v1/deployments`, although its [route table](https://platform.claude.com/docs/en/api/claude-platform-on-aws-iam-actions) does not list it.

There, each run creates its session as an IAM role of your AWS account ([scheduled deployments](https://platform.claude.com/docs/en/managed-agents/scheduled-deployments)). Creating a deployment for an agent whose execution identity is not an `aws_role` fails with a 400: `On Claude Platform on AWS a deployment runs as the agent's AWS role. This agent has no execution_identity of type aws_role, so the deployment could never run.` The role's trust policy must let the `aws-external-anthropic.amazonaws.com` service principal call `sts:AssumeRole` and `sts:SetSourceIdentity`, the role needs `aws-external-anthropic:CreateSession`, `sts:GetWebIdentityToken` and `sts:TagGetWebIdentityToken`, and whoever sets the role on the agent needs `iam:PassRole` on it, in the same account. Set it in the agent's `execution_identity` (see `anthropic_agent`).

<!-- schema generated by tfplugindocs -->
## Schema

### Required

- `agent_id` (String) ID of the `agent` to deploy (`agent_...`). Accepts only the plain agent ID, which pins the latest version at create time and re-pins to the latest version on every update. The agent must exist and not be archived.
- `environment_id` (String) ID of the `environment` defining the container configuration for sessions created from this deployment.
- `initial_events` (String) JSON array of events sent to each session immediately after creation. At least 1, maximum 50. Each element is one of the API's `user.message`, `user.define_outcome`, or `system.message` event shapes, e.g. `jsonencode([{type = "user.message", content = [{type = "text", text = "..."}]}])`.
- `name` (String) Human-readable name for the deployment.

### Optional

> **NOTE**: [Write-only arguments](https://developer.hashicorp.com/terraform/language/resources/ephemeral#write-only-arguments) are supported in Terraform 1.11 and later.

- `budget` (String) JSON object for a hard spend ceiling: sessions stop issuing new model requests once the tracked list cost reaches `max_list_cost`, e.g. `jsonencode({max_list_cost = {amount = "2500", currency = "USD"}, type = "limit"})`. Cannot be cleared once set — clearing it in config forces replacement of the deployment.
- `description` (String) Description of what the deployment does.
- `metadata` (Map of String) Arbitrary key-value metadata. Maximum 16 pairs, keys up to 64 characters, values up to 512 characters.
- `paused` (Boolean) Whether the deployment is paused. Changing this calls the dedicated pause/unpause endpoints rather than the general update endpoint. Default: `false`.
- `repository_authorization_tokens_wo` (Map of String, Sensitive, [Write-only](https://developer.hashicorp.com/terraform/language/resources/ephemeral#write-only-arguments)) GitHub authorization tokens for the `github_repository` entries of `resources`, keyed by the repository `url` exactly as written in `resources`. Write-only: never stored in the plan or the state. `authorization_token` is rejected inside `resources`, whose value is not sensitive; set the token here. The API requires a token for every `github_repository`, public repositories included, on create and on every update, so keep the tokens in the configuration. Requires `repository_authorization_tokens_wo_version`. Requires Terraform 1.11 or later.
- `repository_authorization_tokens_wo_version` (Number) Increment this value to send changed `repository_authorization_tokens_wo` on the next `terraform apply`. Terraform cannot diff write-only values, so this field is the rotation mechanism. Like any update, a rotation also re-pins the deployment to the latest version of its agent (see `agent_id`).
- `resources` (String) JSON array of resources (e.g. repositories, files, memory stores) mounted into each session's container. Maximum 500. Full replacement on update; cannot be cleared once set — clearing it in config forces replacement of the deployment.
- `schedule` (Attributes) 5-field POSIX cron schedule. A deployment without a schedule only runs when triggered manually (outside the scope of this resource). Cannot be cleared once set — the update API has no way to remove a schedule, so clearing it in config forces replacement of the deployment. (see [below for nested schema](#nestedatt--schedule))
- `vault_ids` (List of String) Vault IDs supplying stored credentials for sessions created from this deployment. Maximum 50. Full replacement on update; cannot be cleared once set — clearing it in config forces replacement of the deployment.

### Read-Only

- `archived_at` (String) RFC 3339 timestamp of when the deployment was archived, or null while it is live.
- `created_at` (String) RFC 3339 timestamp of when the deployment was created.
- `id` (String) Unique deployment identifier assigned by the API (`depl_...`).
- `status` (String) Lifecycle status of the deployment: `active` or `paused`.
- `updated_at` (String) RFC 3339 timestamp of when the deployment was last updated.

<a id="nestedatt--schedule"></a>
### Nested Schema for `schedule`

Required:

- `expression` (String) 5-field POSIX cron expression: minute hour day-of-month month day-of-week (e.g. `0 9 * * 1-5` for weekdays at 9am).
- `timezone` (String) IANA timezone identifier (e.g. `America/Los_Angeles`, `UTC`).

## Import

Import an existing deployment using its ID:

```shell
terraform import anthropic_deployment.example <deployment_id>
```
