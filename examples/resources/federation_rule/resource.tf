# Trust GitHub Actions' OIDC issuer so its workflow tokens can be exchanged for
# short-lived Anthropic access tokens (no long-lived API key stored in CI).
resource "anthropic_federation_issuer" "github_actions" {
  issuer_url = "https://token.actions.githubusercontent.com"
  name       = "github-actions"
}

# Identity minted tokens act as.
resource "anthropic_service_account" "gha_deploy" {
  name = "gha-deploy"
}

# Bind the issuer to the service account: only workflow tokens whose `sub`
# claim matches this repository's main-branch deploy job qualify.
resource "anthropic_federation_rule" "gha_deploy" {
  name        = "gha-deploy"
  description = "GitHub Actions deploy workflow on main"
  issuer_id   = anthropic_federation_issuer.github_actions.id

  match = {
    # GitHub's immutable subject format: owner ID and repository ID after
    # each "@". A repository still on the older name format has
    # "repo:my-org/my-repo:ref:refs/heads/main" instead.
    subject_prefix = "repo:my-org@12345678/my-repo@123456789:ref:refs/heads/main"
    # Names can be registered again by someone else after a rename, a
    # transfer or a deletion; GitHub's numeric IDs are not reused. Keep these
    # claims with either subject format (placeholders; print yours with
    # `gh api repos/my-org/my-repo --jq '.id, .owner.id'`).
    claims = {
      repository_id       = "123456789"
      repository_owner_id = "12345678"
    }
  }

  target = {
    service_account_id = anthropic_service_account.gha_deploy.id
  }

  oauth_scope  = "workspace:developer"
  workspace_id = "wrkspc_01HMrPGQfWoZ5LnhFhxuvNsm"

  token_lifetime_seconds = 900
}

output "federation_rule_id" {
  description = "ID of the federation rule."
  value       = anthropic_federation_rule.gha_deploy.id
}

output "federation_rule_issuer_name" {
  description = "Name of the issuer the rule is bound to."
  value       = anthropic_federation_rule.gha_deploy.issuer_name
}
