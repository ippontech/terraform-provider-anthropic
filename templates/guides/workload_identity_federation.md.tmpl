---
page_title: "Bootstrap Workload Identity Federation with Terraform"
subcategory: "Guides"
description: |-
  End-to-end walkthrough: obtain an org:admin token, create the one Console-only rule, then manage issuers, service accounts and workspace-scoped rules with this provider so CI workloads call the Anthropic API without a long-lived key.
---

# Bootstrap Workload Identity Federation with Terraform

[Workload Identity Federation](https://platform.claude.com/docs/en/manage-claude/workload-identity-federation) (WIF) lets a workload such as a GitHub Actions job exchange the short-lived OIDC token its platform already gives it for a short-lived Anthropic access token, so no Anthropic API key is stored in CI. Three objects make that work:

| Object | Resource | What it is |
|---|---|---|
| Federation issuer (`fdis_...`) | `anthropic_federation_issuer` | An OIDC identity provider your organization trusts, and how its signing keys are fetched. |
| Service account (`svac_...`) | `anthropic_service_account` | The non-human identity a minted token acts as. It carries no authorization on its own; workspace memberships (`anthropic_service_account_workspace`) say where it may act. |
| Federation rule (`fdrl_...`) | `anthropic_federation_rule` | Binds an issuer to a service account: tokens from the issuer whose claims match the rule mint access tokens for the service account, with a given OAuth scope, in the workspaces the rule is enabled for (`anthropic_federation_rule_workspace` adds more). |

The per-resource pages document each object. This guide covers the setup they exist for: the credential the provider needs, the one step the API cannot do for itself, a complete configuration, how the workload consumes it, and the operational rules that differ from most Terraform resources.

## 1. The credential: an `org:admin` OAuth bearer token

The WIF endpoints reject API keys, including Admin API keys, for reads as well as writes. The provider therefore needs its third credential, `auth_token` (or `ANTHROPIC_AUTH_TOKEN`): an OAuth bearer token carrying the `org:admin` scope. The scope is only granted to organization members with the admin, owner or primary owner role, and it applies to the whole organization regardless of workspace.

Obtain one interactively with the [`ant` CLI](https://platform.claude.com/docs/en/cli-sdks-libraries/cli/quickstart), under a profile reserved for administration:

```bash
ant auth login --profile admin --scope "org:admin"
export ANTHROPIC_AUTH_TOKEN="$(ant auth print-credentials --profile admin --access-token)"
```

```hcl
provider "anthropic" {
  # Reads ANTHROPIC_AUTH_TOKEN when unset. Keep an api_key for the
  # resources that need one; admin_api_key is optional with this token
  # (plugins, RBAC groups and spend limits excepted).
  # auth_token = "sk-ant-oat01-..."
}
```

Three things to know about this token:

- **It is short-lived.** A long `terraform apply` can outlive it and start failing with `401`. Re-run the `export` line immediately before every run (the CLI refreshes the token on export); the provider cannot refresh a token it was handed. To skip the export, give the provider `cli = { profile = "admin" }` instead and unset `ANTHROPIC_AUTH_TOKEN`, which would otherwise still win: the provider reads the login itself and refreshes it (see [`ant` CLI login](../#ant-cli-login-cli)).
- **A workload doesn't need it.** Once the bootstrap rule exists, the provider's `federation` block exchanges the workload's own identity token and refreshes the result, see below. The standard credential has the same option: a workload that manages a workspace's resources (agents, skills, vaults...) rather than WIF itself mints it through `api_federation` ([section 4](#4-how-the-workload-consumes-the-rule)).
- **`ant auth login --profile admin` also makes that profile active for the CLI.** The provider ignores profiles unless it has a `cli` block (every client is built from the resolved credential and nothing else), but the `ant` CLI and SDKs in the same shell do not. Switch back with `ant profile activate default` and unset the variable when you are done.

### Letting the provider mint the token in CI

Once the bootstrap rule of [section 2](#2-the-once-per-organization-bootstrap) exists, a pipeline needs no token step: give the provider the rule and a way to fetch the platform's identity token, and it performs the [jwt-bearer exchange](https://platform.claude.com/docs/en/manage-claude/workload-identity-federation#authenticate-from-your-workload) itself. It exchanges again before the access token expires, fetching a fresh identity token each time, so an apply longer than `token_lifetime_seconds` keeps working. On GitHub Actions (with `permissions: id-token: write` on the job):

```hcl
provider "anthropic" {
  federation = {
    organization_id    = "00000000-0000-0000-0000-000000000000"
    federation_rule_id = "fdrl_..."
    service_account_id = "svac_..."
    # The exchange accepts a token with a jti claim, as GitHub's are, only
    # once, so one is requested per exchange.
    # The command is run without a shell; this one needs a pipe and the
    # runner's variables, so it names sh as the program. --max-time keeps a
    # stalled request from outliving the provider's 30-second stop.
    identity_token_command = [
      "sh", "-c",
      "curl -sSf --max-time 20 -H \"Authorization: Bearer $ACTIONS_ID_TOKEN_REQUEST_TOKEN\" \"$ACTIONS_ID_TOKEN_REQUEST_URL&audience=https://api.anthropic.com\" | jq -r .value",
    ]
  }
}
```

The three IDs are those of the bootstrap rule, your organization and the rule's target service account; they can also come from `ANTHROPIC_ORGANIZATION_ID`, `ANTHROPIC_FEDERATION_RULE_ID` and `ANTHROPIC_SERVICE_ACCOUNT_ID`, with `federation = {}` in the configuration. Other platforms only change the identity token source: `identity_token_file` for a token the platform writes to disk (a Kubernetes projected service account token), or a command that prints one (`az account get-access-token --resource <app-client-id> --query accessToken -o tsv` for an Entra application, `gcloud auth print-identity-token --audiences=...` on Google Cloud).

### Identity tokens from AWS and Google Cloud workloads

This section is about an organization on the Claude API (`api.anthropic.com`) whose workloads run on AWS or Google Cloud. It does not apply to an organization on Claude Platform on AWS or Claude Models on Google Cloud, whose gateways accept no Anthropic OAuth token: the provider's `aws` and `google_cloud` blocks authenticate there with the cloud's own credentials.

**AWS**: the STS `GetWebIdentityToken` API returns an AWS-signed token asserting the caller's IAM role, wherever the workload has AWS credentials (Lambda, EC2, ECS, EKS, CodeBuild); see [Use WIF with AWS](https://platform.claude.com/docs/en/manage-claude/wif-providers/aws). The AWS account must enable outbound web identity federation once (`aws iam enable-outbound-web-identity-federation`), the role needs `sts:GetWebIdentityToken`, and the API is only served by regional STS endpoints, hence `--region`. The issuer URL is unique to the AWS account: `aws iam get-outbound-web-identity-federation-info` prints it.

```hcl
resource "anthropic_federation_issuer" "aws_sts" {
  name       = "aws-sts"
  issuer_url = "https://00000000-0000-0000-0000-000000000000.tokens.sts.global.api.aws"

  jwks = {
    type = "discovery"
  }
}

resource "anthropic_service_account" "aws_worker" {
  name = "aws-inference-worker"
}

resource "anthropic_federation_rule" "aws_worker" {
  name      = "aws-inference-worker"
  issuer_id = anthropic_federation_issuer.aws_sts.id

  # sub is the calling role's ARN: match the exact role.
  match = {
    subject_prefix = "arn:aws:iam::123456789012:role/inference-worker"
    audience       = "https://api.anthropic.com"
  }

  target = {
    service_account_id = anthropic_service_account.aws_worker.id
  }

  oauth_scope            = "workspace:developer"
  workspace_id           = "wrkspc_01HMrPGQfWoZ5LnhFhxuvNsm"
  token_lifetime_seconds = 900
}
```

A Terraform run on AWS whose bootstrap rule (section 2) matches its role fetches its identity token the same way, through the AWS CLI:

```hcl
provider "anthropic" {
  alias = "from_aws"

  federation = {
    organization_id    = "00000000-0000-0000-0000-000000000000"
    federation_rule_id = "fdrl_..."
    service_account_id = "svac_..."
    identity_token_command = [
      "aws", "sts", "get-web-identity-token",
      "--region", "us-east-1",
      "--audience", "https://api.anthropic.com",
      "--signing-algorithm", "RS256",
      "--duration-seconds", "900",
      "--query", "WebIdentityToken", "--output", "text",
    ]
  }
}
```

**Google Cloud**: the metadata server of Cloud Run, Cloud Functions, Compute Engine, App Engine and GKE with Workload Identity returns a Google-signed identity token for the attached service account; see [Use WIF with Google Cloud](https://platform.claude.com/docs/en/manage-claude/wif-providers/gcp). One issuer, `https://accounts.google.com`, covers them all. Its `sub` is the service account's numeric unique ID, which has no stable prefix, so match it exactly with `claims` (with the `email` beside it), never with `subject_prefix`: a prefix with a trailing `*` would match service accounts of every Google Cloud project. `gcloud iam service-accounts describe <email> --format='value(uniqueId)'` prints the ID.

```hcl
resource "anthropic_federation_issuer" "google" {
  name       = "gcp"
  issuer_url = "https://accounts.google.com"

  jwks = {
    type = "discovery"
  }
}

resource "anthropic_service_account" "gcp_worker" {
  name = "gcp-inference-worker"
}

resource "anthropic_federation_rule" "gcp_worker" {
  name      = "gcp-inference-worker"
  issuer_id = anthropic_federation_issuer.google.id

  match = {
    audience = "https://api.anthropic.com"
    claims = {
      sub   = "104892101234567890123"
      email = "inference-worker@my-project.iam.gserviceaccount.com"
    }
  }

  target = {
    service_account_id = anthropic_service_account.gcp_worker.id
  }

  oauth_scope            = "workspace:developer"
  workspace_id           = "wrkspc_01HMrPGQfWoZ5LnhFhxuvNsm"
  token_lifetime_seconds = 900
}

provider "anthropic" {
  alias = "from_google_cloud"

  federation = {
    organization_id    = "00000000-0000-0000-0000-000000000000"
    federation_rule_id = "fdrl_..."
    service_account_id = "svac_..."
    # format=full adds the email claim the rule matches.
    identity_token_command = [
      "sh", "-c",
      "curl -sSf --max-time 20 -H 'Metadata-Flavor: Google' 'http://metadata.google.internal/computeMetadata/v1/instance/service-accounts/default/identity?audience=https://api.anthropic.com&format=full'",
    ]
  }
}
```

## 2. The once-per-organization bootstrap

An OAuth caller can only create or modify federation rules whose `oauth_scope` is `workspace:developer` or `workspace:inference`. The scope that lets a workload manage WIF itself, `org:admin`, can only be granted from the Claude Console: giving automation organization-admin access is a deliberate human action, so the API refuses to bootstrap it.

The consequence for Terraform is a single manual step per organization:

1. Declare the admin service account in Terraform and apply it from a workstation with the user token of section 1. Setting `organization_role = "admin"` needs an interactive credential, which that token is, and doing this first keeps the immutable `name` under Terraform's control and spares an import later:

   ```hcl
   resource "anthropic_service_account" "infra_bootstrap" {
     name              = "infra-bootstrap"
     description       = "Manages WIF configuration from the infrastructure repository"
     organization_role = "admin"
   }
   ```

2. In the Console, go to **Settings → Workload identity → Connect workload** and create one federation rule for your infrastructure workload (for example the GitHub Actions workflow of the repository holding this Terraform configuration). Under **Advanced rule options**, set the OAuth scope to `org:admin` and pick the **existing admin service account** created in step 1 as the target. For a GitHub Actions workload, the rule must also match the `repository_id` and `repository_owner_id` claims of that repository (see the second warning below); for a GitLab CI workload, the `project_id` and `namespace_id` claims of that project (third warning). If the wizard does not offer claim matches, add them by editing the rule in the Console right after creating it, and do not use the rule before it has them. The rule is then the only Console-owned object.
3. Bring the rule under Terraform's control. The provider cannot create or change an `org:admin` rule, but it can import and read one, so declare the rule exactly as the Console created it and import it by the `fdrl_...` ID shown in the Console (or listed by `data.anthropic_federation_rules`). The wizard also registered the issuer, which gets the same treatment (an organization holds one issuer per `issuer_url`, so a fresh `resource` for it would fail with a `409`):

   ```hcl
   # Registered by the Connect workload wizard; imported, never recreated.
   resource "anthropic_federation_issuer" "github_actions" {
     name       = "github-actions"
     issuer_url = "https://token.actions.githubusercontent.com"
   }

   # Created in the Console (step 2). Read-only for the provider: any change
   # to it happens in the Console and is then reflected here.
   resource "anthropic_federation_rule" "infra_bootstrap" {
     name        = "infra-bootstrap"
     description = "Lets the infrastructure repository manage WIF"
     issuer_id   = anthropic_federation_issuer.github_actions.id

     match = {
       # Pinned to one protected branch, see the warnings below. GitHub's
       # immutable subject format: owner ID and repository ID after each "@".
       subject_prefix = "repo:my-org@12345678/infra@123456789:ref:refs/heads/main"
       # Names can be registered again by someone else once the repository
       # or its owner is renamed, transferred or deleted; GitHub's numeric
       # IDs are not reused. Set both in the Console rule too.
       claims = {
         repository_id       = "123456789"
         repository_owner_id = "12345678"
       }
     }

     target = {
       service_account_id = anthropic_service_account.infra_bootstrap.id
     }

     oauth_scope = "org:admin"
     # The wizard requires a workspace even for an org:admin rule. Set the
     # one you picked, or the plan will want to change it.
     workspace_id = "wrkspc_01ABC..."
   }

   import {
     to = anthropic_federation_issuer.github_actions
     id = "fdis_01ABC..."
   }

   import {
     to = anthropic_federation_rule.infra_bootstrap
     id = "fdrl_01ABC..."
   }
   ```

   Apply, then run `terraform plan` and adjust the configuration until it is empty: with `oauth_scope = "org:admin"` a non-empty plan cannot be applied, it only means the declaration does not match the Console. [Section 5](#5-importing-console-created-objects) lists the two wizard details that usually need reconciling (`workspace_id` and an unset `match.audience`). Drop the `import` blocks once the state holds both objects.

4. Everything else, including every workspace-scoped rule, can now be created from Terraform, either by a human running `terraform apply` with the token from section 1, or by that bootstrapped workload through the provider's `federation` block ([Letting the provider mint the token in CI](#letting-the-provider-mint-the-token-in-ci)).

~> **Warning**: Match the bootstrap rule to one exact workload identity, never a broad pattern. `subject_prefix` is an exact match unless the value ends in `*`. For GitHub Actions, pin it to a protected branch such as `repo:my-org@12345678/my-repo@123456789:ref:refs/heads/main`. A trailing wildcard such as `repo:my-org@12345678/my-repo@123456789:*` also matches `pull_request` runs, including runs from forks, so anyone able to open a pull request could mint an `org:admin` token.

~> **Warning**: Bind every GitHub Actions rule to the numeric IDs of the repository and of its owner, never to their names alone. GitHub has two `sub` formats (see [Immutable subject claims](https://docs.github.com/en/actions/reference/security/oidc#immutable-subject-claims)). On github.com, a repository created, renamed or transferred after July 15, 2026, or opted in from its OIDC settings, gets `repo:my-org@12345678/my-repo@123456789:ref:refs/heads/main`, with the owner ID and the repository ID after each `@`. An older repository that has not opted in, and every repository on GitHub Enterprise Server, keeps `repo:my-org/my-repo:ref:refs/heads/main`, which holds names only, like the `repository` and `repository_owner` claims. Once a repository or its owner is renamed, transferred or deleted, the old `owner/repo` name can be taken again, by whoever may create repositories under that owner, or by anyone once the owner name itself is free, and a rule that matches names only would then accept the new holder's workflows. So every GitHub rule in this guide also matches `claims = { repository_id = "...", repository_owner_id = "..." }`, whichever format its subject has: keep those claims. Opting an older repository in to the immutable format is worth doing, but it changes that repository's `sub` like a rename does: a rule whose `subject_prefix` is in the name format stops matching from then on, the `org:admin` bootstrap rule included, so plan it as [section 6](#6-operational-notes) describes. Both claims are strings in the token, so quote the numbers. The examples use the immutable format; for a repository still on the name format, write `subject_prefix` without the `@<id>` parts and keep the claims. `gh api repos/my-org/my-repo --jq '.id, .owner.id'` prints the repository ID, then the owner ID: record them while the repository is where you expect it, since the command follows renames and answers for whoever holds the name today. [Section 6](#6-operational-notes) says what to do with a rule when its repository moves.

~> **Warning**: Bind every GitLab CI rule to the project ID and the namespace ID, never to the project path alone. By default the `sub` of a GitLab ID token is `project_path:my-group/my-project:ref_type:branch:ref:main`: it holds the path only, like the `project_path` and `namespace_path` claims. Once the project or one of its groups is renamed, transferred or deleted, the old path is free: GitLab redirects it only until another project or group takes it, and on gitlab.com anyone can register one. A rule that matches the path alone would then accept the pipelines of the new holder. Current GitLab versions refuse to issue an ID token whose `sub` holds a path that another project used before (see [`ID token issuance is disabled`](https://docs.gitlab.com/ci/secrets/id_token_authentication/#error-id-token-issuance-is-disabled)), but an older self-managed instance does not, so the rule must not depend on it.So every GitLab rule also matches `claims = { project_id = "...", namespace_id = "..." }` (see [Token payload](https://docs.gitlab.com/ci/secrets/id_token_authentication/#token-payload)): `project_id` stays the same for the life of the project and is never given to another one, and `namespace_id` is the ID of the group, subgroup or user namespace that holds the project, which changes only when the project is transferred. Both are strings in the token, so quote the numbers. A privileged rule, the `org:admin` bootstrap rule first, also pins `sub` to one protected branch and matches `ref_protected = "true"` (a string too), so that only a pipeline on a protected ref of that one project qualifies. Read the three values from a token issued to a pipeline of the project (the `jq` command of the [WIF reference](https://platform.claude.com/docs/en/manage-claude/wif-reference#troubleshoot-a-failed-exchange) decodes it), or from the project's page and `GET /api/v4/projects/<id>` (`id` and `namespace.id`), while the project is where you expect it: a lookup by path answers for whoever holds the path today. A project can also change the components of its `sub` (`ci_id_token_sub_claim_components` in the projects API), so check the `sub` of a real token before writing `subject_prefix`; whatever its format, keep the claims. [Section 6](#6-operational-notes) says what to do with a rule when its project moves.

That pin has a cost: the WIF endpoints have no read-only scope, so a `terraform plan` needs `org:admin` exactly like the apply, and a rule pinned to `refs/heads/main` means no plan of the WIF configuration in pull-request pipelines. If plans on pull requests matter, the bounded alternative on GitHub is a prefix that still excludes `pull_request` subjects (their `sub` ends in `:pull_request`, with no `ref:` segment): `subject_prefix = "repo:my-org@12345678/my-repo@123456789:ref:refs/heads/*"` together with `claims = { repository_id = "123456789", repository_owner_id = "12345678" }` matches any branch of that one repository, so anyone who can push a branch to it, but never a fork nor another repository that later takes over the name. On GitLab the equivalent is `subject_prefix = "project_path:my-group/my-project:ref_type:branch:ref:*"` together with `claims = { project_id = "12345678", namespace_id = "2345678" }`. The path in `sub` does not make that wildcard safe by itself: it names whichever project holds the path today, so the two ID claims are what ties the rule to your project, and the rule must not exist without them. Even with them, the wildcard admits everyone who can run a branch pipeline in the project, by default every member with the Developer role, and each of them can then mint an `org:admin` token from a branch of their own. It also drops `ref_protected = "true"`, which an unprotected branch never carries. Accept it only if you would give all those members organization admin rights; otherwise keep the exact pin on a protected branch.

One consequence to plan for: an OAuth caller cannot update an issuer that backs a rule with a scope other than `workspace:developer` or `workspace:inference`, and an organization can hold only **one issuer per `issuer_url`**. With GitHub Actions there is a single issuer URL, so the bootstrap rule and every workspace-scoped rule necessarily share the same `github-actions` issuer, and that issuer becomes read-only for Terraform: `terraform plan` still tracks it (import it, see [section 5](#5-importing-console-created-objects)), but any change to its `jwks`, `max_jwt_lifetime_seconds` or `check_jti` must be made in the Console. Only a bootstrap workload on a different identity provider (with its own issuer URL) avoids this.

Two things are possible from Terraform even for the Console-created objects: they can be [imported](#5-importing-console-created-objects) into state and read (a rule with `oauth_scope = "org:admin"` is readable through `anthropic_federation_rule`, it just cannot be created or changed by the provider), and a service account with `organization_role = "admin"` can be declared, but setting that role requires an interactive credential (a user token or a Console session), so a workload-minted token cannot create or promote one.

## 3. A complete example: GitHub Actions to a workspace

The configuration below trusts GitHub Actions, creates a developer service account, makes it a member of a production workspace, lets the `main` branch of one repository act as it there, and optionally enables the same rule for a staging workspace.

```hcl
terraform {
  required_version = ">= 1.11"
  required_providers {
    # WIF resources exist from 1.35, the list data sources of section 5
    # from 1.40.
    anthropic = {
      source  = "ippontech/anthropic"
      version = "~> 1.40"
    }
  }
}

provider "anthropic" {
  # ANTHROPIC_AUTH_TOKEN (section 1) serves the WIF resources and, with no
  # admin_api_key, data.anthropic_organization too.
}

variable "production_workspace_id" {
  type = string
}

variable "staging_workspace_id" {
  type    = string
  default = null
}

# 1. Trust GitHub Actions' OIDC issuer. The issuer URL is publicly reachable
#    over HTTPS, so the default "discovery" mode fetches GitHub's signing keys
#    from its /.well-known/openid-configuration document. GitHub tokens are
#    short-lived: cap the accepted iat->exp spread accordingly instead of the
#    API default of 1h.
resource "anthropic_federation_issuer" "github_actions" {
  name       = "github-actions"
  issuer_url = "https://token.actions.githubusercontent.com"

  jwks = {
    type = "discovery"
  }

  max_jwt_lifetime_seconds = 600
}

# 2. The identity minted tokens act as. "developer" is the default and the
#    right role for an inference or deploy workload.
resource "anthropic_service_account" "gha_deploy" {
  name              = "gha-deploy"
  description       = "GitHub Actions deploy workflow of my-org/my-repo"
  organization_role = "developer"
}

# 3. A service account can only act in a workspace it is a member of. Every
#    service account is implicitly a member of the organization's default
#    workspace; any other workspace needs an explicit membership.
resource "anthropic_service_account_workspace" "gha_deploy_production" {
  service_account_id = anthropic_service_account.gha_deploy.id
  workspace_id       = var.production_workspace_id
  workspace_role     = "workspace_developer"
}

# 4. Bind the issuer to the service account. Only workflow tokens whose `sub`
#    claim is exactly the main branch of this repository qualify. The subject
#    is in GitHub's immutable format (owner ID and repository ID after each
#    "@"); a repository still on the name format has
#    "repo:my-org/my-repo:ref:refs/heads/main" instead. Names can be
#    registered again by someone else after a rename, a transfer or a
#    deletion, so in both cases the claims pin the numeric repository and
#    owner IDs, which are not reused (placeholders here; print yours with
#    `gh api repos/my-org/my-repo --jq '.id, .owner.id'`).
resource "anthropic_federation_rule" "gha_deploy" {
  name        = "gha-deploy"
  description = "GitHub Actions deploy workflow on main"
  issuer_id   = anthropic_federation_issuer.github_actions.id

  match = {
    subject_prefix = "repo:my-org@12345678/my-repo@123456789:ref:refs/heads/main"
    claims = {
      repository_id       = "123456789"
      repository_owner_id = "12345678"
    }
  }

  target = {
    service_account_id = anthropic_service_account.gha_deploy.id
  }

  # One of the two scopes an OAuth caller may grant.
  oauth_scope = "workspace:developer"

  # Enables the rule in this workspace at creation.
  workspace_id = var.production_workspace_id

  # Minted access tokens live at most this long (capped further by the
  # remaining validity of the identity token).
  token_lifetime_seconds = 900

  # The membership must exist before a minted token can act there.
  depends_on = [anthropic_service_account_workspace.gha_deploy_production]
}

# 5. Optional: enable the same rule for a second workspace. The service
#    account needs a membership there too.
resource "anthropic_service_account_workspace" "gha_deploy_staging" {
  count = var.staging_workspace_id == null ? 0 : 1

  service_account_id = anthropic_service_account.gha_deploy.id
  workspace_id       = var.staging_workspace_id
  workspace_role     = "workspace_developer"
}

resource "anthropic_federation_rule_workspace" "gha_deploy_staging" {
  count = var.staging_workspace_id == null ? 0 : 1

  federation_rule_id = anthropic_federation_rule.gha_deploy.id
  workspace_id       = var.staging_workspace_id

  depends_on = [anthropic_service_account_workspace.gha_deploy_staging]
}

# The workload needs these three values (section 4).
output "federation_rule_id" {
  description = "Value of ANTHROPIC_FEDERATION_RULE_ID in the workload."
  value       = anthropic_federation_rule.gha_deploy.id
}

output "service_account_id" {
  description = "Value of ANTHROPIC_SERVICE_ACCOUNT_ID in the workload."
  value       = anthropic_service_account.gha_deploy.id
}

output "organization_id" {
  description = "Value of ANTHROPIC_ORGANIZATION_ID in the workload."
  value       = data.anthropic_organization.current.id
}

data "anthropic_organization" "current" {}
```

`data.anthropic_organization` is an Admin API call. Without an `admin_api_key`, the provider sends it the same `org:admin` bearer token, so this configuration needs no second credential; when `admin_api_key` (`ANTHROPIC_ADMIN_API_KEY`) is set, the Admin API calls use it instead. The token exchange ignores workspace membership for `org:admin` rules only; for the workspace-scoped rule above, both the membership and the rule enablement must exist.

## 4. How the workload consumes the rule

The workload never calls the exchange endpoint by hand when it uses an [Anthropic SDK](https://platform.claude.com/docs/en/manage-claude/workload-identity-federation#construct-the-sdk-client) or the `ant` CLI. Point the client at the rule with the federation environment variables and construct it with no arguments; it exchanges the identity token on the first request and re-exchanges it before the access token expires.

```yaml
# .github/workflows/deploy.yml
permissions:
  id-token: write   # lets the job request an OIDC token
  contents: read

jobs:
  deploy:
    runs-on: ubuntu-latest
    steps:
      - name: Request the GitHub OIDC token
        run: |
          curl -sS -H "Authorization: Bearer $ACTIONS_ID_TOKEN_REQUEST_TOKEN" \
            "$ACTIONS_ID_TOKEN_REQUEST_URL&audience=https://api.anthropic.com" \
            | jq -r .value > /tmp/anthropic-identity-token

      - name: Run the workload
        env:
          # Plain repository variables: none of these IDs is a secret.
          ANTHROPIC_FEDERATION_RULE_ID: fdrl_...
          ANTHROPIC_SERVICE_ACCOUNT_ID: svac_...
          ANTHROPIC_ORGANIZATION_ID: 00000000-0000-0000-0000-000000000000
          ANTHROPIC_WORKSPACE_ID: wrkspc_...  # only if the rule covers several workspaces
          ANTHROPIC_IDENTITY_TOKEN_FILE: /tmp/anthropic-identity-token
        run: python deploy.py   # anthropic.Anthropic() with no arguments
```

| Variable | Value |
|---|---|
| `ANTHROPIC_FEDERATION_RULE_ID` | The rule's `id` (`fdrl_...`). |
| `ANTHROPIC_SERVICE_ACCOUNT_ID` | The rule's target service account (`svac_...`). |
| `ANTHROPIC_ORGANIZATION_ID` | Your organization UUID. |
| `ANTHROPIC_IDENTITY_TOKEN_FILE` | Path to the platform's OIDC JWT. `ANTHROPIC_IDENTITY_TOKEN` carries the JWT inline instead. |
| `ANTHROPIC_WORKSPACE_ID` | Required only when the rule is enabled for more than one workspace or for all workspaces, to say which one the token is for. |

Leave `ANTHROPIC_API_KEY` and `ANTHROPIC_AUTH_TOKEN` unset in that job: both take precedence over federation in every SDK. The exact audience to request from GitHub, the flags equivalent to these variables and the `ant` CLI's federation profile (needed when one job runs several `ant` commands, since a GitHub token carrying `jti` is accepted once) are covered in the [GitHub Actions provider guide](https://platform.claude.com/docs/en/manage-claude/wif-providers/github-actions) and the [WIF reference](https://platform.claude.com/docs/en/manage-claude/wif-reference#environment-variables).

None of those three IDs is a secret: a token can only be minted by presenting a JWT from the trusted issuer whose claims match the rule. Store them as plain repository variables.

**When the workload is Terraform.** A configuration that manages the workspace's resources (agents, skills, environments, vaults, memory stores, files, deployments) is a workload like any other: the `api_federation` block backs the standard client with the token the rule above mints, in place of `api_key`, and the same variables fill it, so the step `Run the workload` can be a `terraform apply` with:

```hcl
provider "anthropic" {
  api_federation = {
    identity_token_command = [
      "sh", "-c",
      "curl -sSf --max-time 20 -H \"Authorization: Bearer $ACTIONS_ID_TOKEN_REQUEST_TOKEN\" \"$ACTIONS_ID_TOKEN_REQUEST_URL&audience=https://api.anthropic.com\" | jq -r .value",
    ]
  }
}
```

The provider exchanges the identity token itself and exchanges again before the access token expires. The command, as in [section 1](#letting-the-provider-mint-the-token-in-ci), is required with a GitHub token rather than the file the step above writes: the token's `jti` is accepted once, and `terraform apply` exchanges at least twice, since Terraform configures the provider for the plan and again for the apply. The file would pass the plan and fail the apply with `jti_reused`; the step that writes it is then only for the SDK workload. Managing both WIF and the workspace from one configuration takes two rules, since a rule carries a single scope: `federation` against the `org:admin` bootstrap rule, `api_federation` against the workspace rule (the same rule in both is a plan-time error). The two blocks exchange separately, so with a single-use token each needs its own `identity_token_command`: a file shared by both presents the same assertion twice, and the second exchange fails with `jti_reused` (the provider warns at plan time when both blocks read the same file or literal). Leave `ANTHROPIC_API_KEY` unset too: the block ignores it, with a warning.

**Other platforms.** Everything above transposes to any OIDC issuer: register its URL as an `anthropic_federation_issuer`, match its `sub` format in the rule, and give the workload its token in `ANTHROPIC_IDENTITY_TOKEN_FILE` (or `ANTHROPIC_IDENTITY_TOKEN`). On GitLab CI the job requests the token with

```yaml
id_tokens:
  GITLAB_OIDC_TOKEN:
    aud: https://api.anthropic.com
```

and the `sub` claim has by default the form `project_path:<group/project>:ref_type:branch:ref:<branch>` (`ref_type:tag` for tags), which is what `subject_prefix` matches against; the issuer URL is your GitLab instance's base URL. That `sub` holds a path, and a path can be registered again by someone else after a rename, a transfer or a deletion, so it never identifies the project by itself: the rule also matches the project's `project_id` and `namespace_id` claims, as the [third warning of section 2](#2-the-once-per-organization-bootstrap) explains.

```hcl
match = {
  subject_prefix = "project_path:my-group/my-project:ref_type:branch:ref:main"

  # The path in the subject can be taken over by another project; these
  # IDs cannot. All three values are strings in the token.
  claims = {
    project_id    = "12345678"
    namespace_id  = "2345678"
    ref_protected = "true" # only pipelines on a protected branch or tag
  }
}
```

Keep `ref_protected` on every rule that names a protected branch, and drop it only for a rule meant for unprotected branches. [Section 6](#6-operational-notes) says what to do with the rule when the project or its group is renamed, transferred or deleted.

## 5. Importing Console-created objects

Teams that started with the **Connect workload** wizard must import what it created rather than recreate it: names are unique per organization (a second `gha-deploy` rule is a `409`), and so is an issuer's `issuer_url`, so the `github-actions` issuer the wizard registered is the only one the organization can have for `https://token.actions.githubusercontent.com`, and a `resource "anthropic_federation_issuer"` for that URL only ever succeeds as an import. List the existing objects with the data sources, then import by ID:

```hcl
data "anthropic_federation_issuers" "all" {}
data "anthropic_service_accounts" "all" {}
data "anthropic_federation_rules" "all" {}
```

```shell
terraform import anthropic_federation_issuer.github_actions fdis_01ABC...
terraform import anthropic_service_account.gha_deploy svac_01ABC...
terraform import anthropic_federation_rule.gha_deploy fdrl_01ABC...

# Memberships and enablements use composite IDs.
terraform import 'anthropic_service_account_workspace.gha_deploy_production' svac_01ABC...:wrkspc_01XYZ...
terraform import 'anthropic_federation_rule_workspace.gha_deploy_staging[0]' fdrl_01ABC...:wrkspc_01XYZ...
```

Or declare `import` blocks next to the resources (Terraform 1.5+) so the import is part of the plan and can be reviewed like any other change; remove them once applied:

```hcl
import {
  to = anthropic_federation_issuer.github_actions
  id = "fdis_01ABC..."
}

import {
  to = anthropic_service_account.gha_deploy
  id = "svac_01ABC..."
}

import {
  to = anthropic_federation_rule.gha_deploy
  id = "fdrl_01ABC..."
}

import {
  to = anthropic_service_account_workspace.gha_deploy_production
  id = "svac_01ABC...:wrkspc_01XYZ..."
}
```

After importing, run `terraform plan` and reconcile until it is empty. The Console rule with `oauth_scope = "org:admin"` from section 2 can be imported and read but any change to it must still be made in the Console, so its configuration has to match what the API returns exactly. Two wizard details cost a plan/reconcile round otherwise: the wizard requires a `workspace_id` even for an `org:admin` rule (ignored at exchange time but returned by the API), so set the same `workspace_id` in the resource; and it leaves `match.audience` unset, so do not set `audience` in the config even though the identity token carries `aud: https://api.anthropic.com`. The ID claims are the exception to "make the configuration match": if an imported rule does not match `repository_id` and `repository_owner_id` (GitHub Actions), or `project_id` and `namespace_id` (GitLab CI), do not delete them from the configuration to empty the plan. For a workspace-scoped rule, keep them and apply the in-place update; for the `org:admin` rule, add them in the Console first (section 2).

## 6. Operational notes

- **Destroy archives, always.** Issuers, service accounts and rules have no hard-delete endpoint, so `terraform destroy` archives them (`archived_at` is set, the object disappears from lists and its rules stop minting tokens). Archiving is idempotent. Membership (`anthropic_service_account_workspace`) and enablement (`anthropic_federation_rule_workspace`) removals are real deletes.
- **Order of destruction.** Archiving an issuer or a service account returns `400` while a live rule still references it. Terraform's dependency graph gets this right when the rule is declared with references to both, as above; if you imported objects without references, or archive out-of-band, archive the rule first.
- **Names are unique per organization** for each object type, must match `^[a-z0-9-]+$` and be 1 to 255 characters. A duplicate returns `409`. **`issuer_url` is unique too**: the API rejects a second issuer for a URL the organization already trusts, so one issuer per identity provider, shared by all the rules that trust it (including the Console-created bootstrap rule, see section 2). A service account's `name` is immutable and forces replacement; an issuer's and a rule's can be renamed in place.
- **Scopes an OAuth caller may grant.** `workspace:developer` and `workspace:inference` only. `org:admin` and `workspace:manage_tunnels` rules are Console-only, and an issuer backing one of them cannot be updated by the provider either. A rule granting `org:admin` must also target a service account whose `organization_role` is `admin`.
- **Never use a wildcard subject for a privileged rule.** See the warning in section 2; for workspace-scoped rules, prefer an exact `subject_prefix` plus `claims` matches (`repository_id`, `repository_owner_id`, `ref` on GitHub; `project_id`, `namespace_id`, `ref_protected` on GitLab) over a trailing `*`; if the trailing `*` is unavoidable, pin `ref` in `claims` so pull-request runs from forks never match. A wildcard never replaces the ID claims: it widens which refs match, and the IDs are what keeps another repository or project out.
- **Bind GitHub Actions rules to IDs, and revisit them when the repository moves.** Every GitHub rule matches `repository_id` and `repository_owner_id` in `claims` beside its `subject_prefix` (see the second warning in section 2): names can be registered again by someone else, the IDs cannot. A rule written that way stops matching, rather than matching someone else, when the repository changes. After a rename or a transfer on github.com, or once the repository (or its organization) opts in to immutable subject claims, the repository's `sub` moves to the immutable format, with its new names if they changed, so rewrite `subject_prefix` in full (`repo:<owner>@<owner id>/<repo>@<repo id>:...`) on every rule of that repository. An opt-in is the one change you choose the moment of: an exact `subject_prefix` matches one format only, so the workloads of that repository cannot sign in between the opt-in and the rewrite. Keep that window short, and make sure something other than those workloads can do the rewrite: the `org:admin` bootstrap rule is changed in the Console, and if the Terraform run that manages the other rules signs in through a rule of the same repository, it is locked out until that rule is fixed in the Console or the run is given an `auth_token` (section 1). In all three cases `repository_id` is unchanged, and a transfer to another owner changes `repository_owner_id`, so update that claim too if the new owner is still trusted, otherwise destroy the rule. After a deletion, destroy the rule; a repository created again under the same name has a new `repository_id` and needs a new rule. Do it as part of the move, not after it: a rule without the ID claims and with a name-only subject keeps minting tokens for whoever holds the old name. The `org:admin` bootstrap rule cannot be changed by the provider: change or archive it in the Console, then update its declaration.
- **Bind GitLab CI rules to IDs, and revisit them when the project moves.** Every GitLab rule matches `project_id` and `namespace_id` in `claims` beside its `subject_prefix` (see the third warning in section 2): a path can be registered again by someone else, the IDs cannot. A rule written that way stops matching, rather than matching someone else, when the project changes. After a rename of the project or of one of its groups, `project_id` and `namespace_id` are unchanged and the default `sub` carries the new path, so rewrite `subject_prefix` on every rule of that project. After a transfer to another group or user, the path and `namespace_id` both change: rewrite `subject_prefix` and update the claim if the new namespace is still trusted, otherwise destroy the rule. After a deletion, destroy the rule; a project created again at the same path has a new `project_id` and needs a new rule. Do it as part of the move, not after it: a rule without the ID claims keeps minting tokens for whoever takes the old path. As on GitHub, the `org:admin` bootstrap rule is changed or archived in the Console, and a Terraform run that signs in through a rule of the moved project is locked out until that rule is fixed there or the run is given an `auth_token` (section 1).
- **Token lifetimes.** `max_jwt_lifetime_seconds` on the issuer bounds the identity token you accept; `token_lifetime_seconds` on the rule bounds the access token you mint, itself capped at twice the identity token's remaining validity. Keep both short for CI, but keep `token_lifetime_seconds` well above 120: the SDK refreshes within the last 120 seconds of a token's life, so a shorter one refreshes, and fetches an identity token, on nearly every request.
- **An `auth_token` expires and is never refreshed**, so a plan or apply that runs for a long time may need a fresh export in between: mint it as late as possible and avoid combining WIF changes with slow resources in the same run. The `federation` block has no such limit, since the provider exchanges again before the token expires (see "Letting the provider mint the token in CI" in section 1).

## See also

- [Manage WIF with the Admin API](https://platform.claude.com/docs/en/manage-claude/wif-admin-api): the endpoints this provider wraps, the bootstrap procedure and the permission constraints.
- [WIF reference](https://platform.claude.com/docs/en/manage-claude/wif-reference): environment variables, credential precedence, validation rules, OAuth scopes and error codes.
- Provider resources: `anthropic_federation_issuer`, `anthropic_service_account`, `anthropic_service_account_workspace`, `anthropic_federation_rule`, `anthropic_federation_rule_workspace`, and the matching data sources.
