---
page_title: "Provider: Anthropic"
description: |-
  Use the Anthropic Terraform provider to interact with Anthropic APIs.
---

# Anthropic Provider

The Anthropic provider is used to interact with [Anthropic](https://anthropic.com) APIs.
It allows you to manage and query Anthropic resources such as models.

## Stability

Two words on these pages describe maturity, and they come from two different sources.

- **Experimental** is this provider's own label. An experimental block or attribute works and is tested, but rests on something outside the provider's control (a beta client of the Anthropic SDK, the `ant` CLI's on-disk layout), so it **may change or be removed in a minor release** instead of waiting for the next major version. Its description says so, and a block prints a warning on every plan or apply where that is warranted. Everything not marked experimental follows [semantic versioning](https://semver.org/): a breaking change waits for a major release.
- **Beta** is Anthropic's label for the status of an API: a beta endpoint is called with an `anthropic-beta` header, which each resource page lists in its **Beta header** line, and Anthropic may change it on its own schedule. The provider's compatibility promise still applies to the Terraform schema: when a beta API changes, the provider absorbs the change in a minor release where it can, and otherwise stages the breaking change for the next major. Pages also repeat Anthropic's other status words where they apply, such as *research preview* or *early access*.

A block can be both: the cloud platform blocks below are experimental in this provider and reach APIs that Anthropic serves through beta SDK clients.

## Authentication

The provider accepts three distinct credentials, depending on which resources you manage. At least one must be configured, unless a [cloud platform](#cloud-platforms) block is; they are independent, and configuring one never substitutes for another, with one exception: without an `admin_api_key`, the `org:admin` bearer token also serves the organization resources of a Claude Console organization, spend limits excepted (see [below](#oauth-bearer-token-auth_token--anthropic_auth_token)). Two of them, the API key and the OAuth bearer token, can also be minted by the provider itself through [Workload Identity Federation](#workload-identity-federation-federation), so a workload stores no credential at all.

Anthropic issues several kinds of keys, and each endpoint accepts only some of them ([Admin API authentication](https://platform.claude.com/docs/en/manage-claude/admin-api#authentication), [Admin API keys](https://platform.claude.com/docs/en/manage-claude/admin-api-keys), [API key types](https://platform.claude.com/docs/en/manage-claude/authentication#key-types)). This table says which one to put in which provider argument:

| Provider argument | Key | Prefix | Created in | Use it for |
|---|---|---|---|---|
| `api_key`, or the `api_federation` block | Claude API key (personal, service account or legacy workspace key) scoped to one workspace, or one not scoped to a workspace together with [`workspace_id`](#workspace-workspace_id). With `api_federation`: an OAuth bearer token with the `workspace:developer` scope (or `workspace:inference`, for inference only), scoped to one workspace | `sk-ant-api03-` (`sk-ant-oat01-` with `api_federation`) | Claude Console, [API keys](https://platform.claude.com/settings/keys); with `api_federation`, a Workload Identity Federation token exchange, in place of a stored key | Every resource outside the organization APIs: messages, agents, environments, skills, files, vaults, memory stores, models, etc. |
| `admin_api_key` | Claude Console Admin API key | `sk-ant-admin01-` | Claude Console, [Admin keys](https://platform.claude.com/settings/admin-keys), by a member with the admin role | Workspaces and their members, workspace rate limits, API keys, the organization, organization members and invites, organization webhooks, telemetry destinations, organization and workspace spend limits |
| `admin_api_key` | Personal or service account key **not** scoped to a workspace | `sk-ant-api03-` | Claude Console, [API keys](https://platform.claude.com/settings/keys) | The same resources as a Console Admin API key, with the permissions of the user or service account the key belongs to |
| `admin_api_key` | Claude Enterprise Admin API key, with scopes | `sk-ant-api01-` | claude.ai, [Organization settings > API](https://claude.ai/admin-settings/api-access), by the primary owner | Organization members, invites, RBAC groups, member spend limits, plugins and plugin marketplaces only, according to its [scopes](https://platform.claude.com/docs/en/manage-claude/admin-api-keys#choose-scopes-for-a-claude-enterprise-key): `read:members` (or `read:org_audit`) to read them, `write:members` to change a member's role, remove a member, create or withdraw an invite, `read:rbac_groups` / `write:rbac_groups` for RBAC groups and their members (a key created for all linked organizations), `read:spend_limits` / `write:spend_limits` for spend limits, `read:plugins` / `write:plugins` for plugins, their installation settings and marketplaces |
| `auth_token`, the `federation` block or the `cli` block | OAuth bearer token with the `org:admin` scope | `sk-ant-oat01-` | `ant auth login`, or a Workload Identity Federation token exchange | Service accounts, federation issuers and federation rules, which accept no API key. Without an `admin_api_key`, also these resources of a Claude Console organization: workspaces and their members, workspace rate limits, API keys, external keys, the organization, organization members and invites, organization webhooks, telemetry destinations and compliance settings. Spend limits always take the key |
| `auth_token`, or the `federation` block, in a provider alias of its own | OAuth bearer token with the `workspace:manage_tunnels` scope | Not documented | A Workload Identity Federation token exchange, through a federation rule created in the Console | MCP tunnels and their certificates, which accept no API key (see [`anthropic_tunnel`](resources/tunnel)) |

- `admin_api_key` is sent in the `x-api-key` header whichever kind of key it holds, so the provider needs no setting to tell them apart.
- Of the Admin API endpoints this provider calls, a Claude Enterprise organization can use only the member, invite, RBAC group, spend limit, plugin and plugin marketplace ones; workspaces, API keys and rate limits are Claude Console only ([which endpoints each organization can use](https://platform.claude.com/docs/en/manage-claude/user-management#which-endpoints-can-your-organization-use)). Assigning the `managed` role, on an invite or a member, also needs the `write:rbac_groups` scope, which only a key created for all linked organizations can carry. A call outside the key's scopes returns `403` with the scopes the key has and the scopes the endpoint needs.
- A key acts on the organization it was created in: the provider sends no organization selector. A Claude Enterprise key created for all linked organizations adds the group scopes, `write:rbac_groups` included, since groups belong to the enterprise as a whole; the documentation does not say which organization its member and invite calls act on. If your company uses both Claude Console and Claude Enterprise, create a key in each and configure one [provider alias](https://developer.hashicorp.com/terraform/language/providers/configuration#alias-multiple-provider-configurations) per organization.
- The Admin API accepts the `org:admin` OAuth token on its other Claude Console endpoints too. When `admin_api_key` is not set, the provider sends the bearer token of `auth_token`, the `federation` block or the `cli` block to them, so a configuration that mints its token through Workload Identity Federation stores no Admin API key; those requests follow `ANTHROPIC_BASE_URL`, as every request of the bearer token does. RBAC groups, plugins, plugin marketplaces and spend limits always take the key: without an `admin_api_key`, they fail at plan time with `Missing Admin API Key` (at apply for a data source that Terraform reads only then).
- When `admin_api_key` is set, by the argument or by `ANTHROPIC_ADMIN_API_KEY`, the organization resources send it, to the fixed Admin API URL, whatever bearer token is configured. When the key comes from the variable and the bearer token from the provider block (`auth_token`, `federation` or `cli`), the provider warns that the key is the one in use (`ANTHROPIC_ADMIN_API_KEY Takes Precedence`), since the variable may only be exported for another tool or provider block: set `admin_api_key` in the block to keep the key without the warning, or remove the variable from the run's environment to send the bearer token. On a tunnels alias, whose bearer token cannot serve the Admin API, the warning is expected while another block reads the variable.

For example, a company with one Claude Console organization and one Claude Enterprise organization gives each its own key, and each resource names the configuration it uses (the default one when it names none):

```hcl
# Claude Console organization: the default configuration.
provider "anthropic" {
  admin_api_key = var.console_admin_key # sk-ant-admin01-...
}

# Claude Enterprise organization: a second configuration, under an alias.
provider "anthropic" {
  alias         = "enterprise"
  admin_api_key = var.enterprise_key # sk-ant-api01-..., with the read:members and write:members scopes
}

resource "anthropic_workspace" "data" {
  name = "Data"
}

resource "anthropic_invite" "new_hire" {
  provider = anthropic.enterprise
  email    = "new.hire@example.com"
  role     = "user"
}
```

### API Key (`api_key` / `ANTHROPIC_API_KEY`)

Required for all inference resources: `anthropic_message`, `anthropic_agent`, `anthropic_skill`, models, token counting, etc.

Generate one in the [Anthropic Console → API Keys](https://platform.claude.com/settings/keys). A key scoped to one workspace needs nothing more. A key that is not must name the workspace each request acts in, or the API rejects the request with a `400` ([Select a workspace](https://platform.claude.com/docs/en/manage-claude/authentication#select-a-workspace)): set `workspace_id`, and the provider sends it in the `anthropic-workspace-id` header (see [Workspace](#workspace-workspace_id) below).

**Environment variable** (recommended):

```bash
export ANTHROPIC_API_KEY="sk-ant-api03-..."
```

**Provider argument**:

```hcl
provider "anthropic" {
  api_key = "sk-ant-api03-..."
}
```

A workload with Workload Identity Federation needs no key: the [`api_federation` block](#workload-identity-federation-for-the-standard-client-api_federation) mints the standard client's credential from the workload's own identity token.

### Workspace (`workspace_id`)

API keys are [personal or service account keys](https://platform.claude.com/docs/en/manage-claude/authentication#key-types), bound to an identity rather than to a workspace. A key created for a single workspace needs nothing more. A key that is not must say which workspace each request acts in, or the API answers `400 anthropic-workspace-id is required when authenticating with an identity-linked API key`. Set `workspace_id` and the provider sends that header on every request of the standard client, so one key serves one provider alias per workspace:

```hcl
provider "anthropic" {
  alias        = "prod"
  workspace_id = "wrkspc_01..."
}

provider "anthropic" {
  alias        = "staging"
  workspace_id = "wrkspc_02..."
}
```

Leave it unset with a single-workspace key: the API answers `404 Workspace not found` to any `anthropic-workspace-id` header on such a key, even one naming the key's own workspace. For the same reason `workspace_id` has no environment fallback: `ANTHROPIC_WORKSPACE_ID` is the Anthropic SDKs' federation variable, often exported for other tools in the same job, and it is read by `federation.workspace_id` and `api_federation.workspace_id` only. The header goes on the standard client only: the Admin API is organization-wide, and a federated `org:admin` bearer selects its workspace at exchange time. When the standard client is itself federated (`api_federation`), `workspace_id` selects the workspace of the exchange instead of becoming a header, see that block. An SDK profile's `workspace_id` is never read. A `workspace_id` unknown at plan time (a reference to a workspace created in the same run) is an error, as for the `federation` block: use a separate configuration or a known ID.

### Admin API Key (`admin_api_key` / `ANTHROPIC_ADMIN_API_KEY`)

Used for the organization resources and data sources built on the Admin API: workspaces and their members, workspace rate limits, API keys, external keys, the organization, organization members and invites, organization webhooks, telemetry destinations and compliance settings. Without it, an `org:admin` bearer token (`auth_token`, `federation` or `cli`) serves the Claude Console ones, spend limits excepted. This is a separate credential scoped to your whole organization rather than a single workspace.

For a Claude Console organization, generate one in the [Claude Console → Admin keys](https://platform.claude.com/settings/admin-keys) page. For a Claude Enterprise organization, the primary owner creates a key with the scopes you need in [claude.ai → Organization settings → API](https://claude.ai/admin-settings/api-access); it reaches the organization members, invites, RBAC groups, member spend limits, plugins and plugin marketplaces only. A personal or service account key that is not scoped to a workspace is accepted too. See the table above.

**Environment variable** (recommended):

```bash
export ANTHROPIC_ADMIN_API_KEY="sk-ant-admin01-..."
```

**Provider argument**:

```hcl
provider "anthropic" {
  admin_api_key = "sk-ant-admin01-..."
}
```

The `admin_api_key` is optional — you only need it for the organization resources listed above.

### OAuth Bearer Token (`auth_token` / `ANTHROPIC_AUTH_TOKEN`)

Required for the endpoints that reject API keys outright and expect an `Authorization: Bearer` header carrying the `org:admin` scope — currently the [Workload Identity Federation admin endpoints](https://platform.claude.com/docs/en/manage-claude/wif-admin-api). An Admin API key is **not** accepted there, for reads or for writes.

Obtain a token with the `ant` CLI:

```bash
ant auth login --profile admin --scope "org:admin"
export ANTHROPIC_AUTH_TOKEN="$(ant auth print-credentials --profile admin --access-token)"
```

**Provider argument**:

```hcl
provider "anthropic" {
  auth_token = "sk-ant-oat01-..."
}
```

~> **Warning**: These tokens are short-lived. A long `terraform apply` can outlive the token and start failing with `401`. Mint a fresh token immediately before the run; the provider cannot refresh a token it was handed. Use the `federation` or `cli` block below when it needs to.

The `auth_token` is optional — you need it for federation resources and MCP tunnels, and an `org:admin` one also serves the Claude Console organization resources, spend limits excepted, when no `admin_api_key` is set.

MCP tunnels (`anthropic_tunnel`, `anthropic_tunnel_certificate`, and the `anthropic_tunnel`, `anthropic_tunnels` and `anthropic_tunnel_certificates` data sources) reject API keys too, but need a bearer token with the `workspace:manage_tunnels` scope instead of `org:admin`. One provider block carries one bearer token, so give the tunnel resources their own aliased provider block; see [`anthropic_tunnel`](resources/tunnel). A Claude Console organization resource other than a spend limit (a workspace, a member, an API key...) declared on that alias by mistake is not caught at configuration time: without an `admin_api_key`, the block's bearer token stands in for it, so the resource sends the tunnels token instead of failing with `Missing Admin API Key`, and the API refuses the request, at apply, or at plan for a data source.

For the end-to-end setup (the one Console-only bootstrap rule, a complete GitHub Actions example, how the workload consumes the rule, importing wizard-created objects), see the [Workload Identity Federation guide](guides/workload_identity_federation).

### Workload Identity Federation (`federation`)

Instead of `auth_token`, the provider can obtain the `org:admin` bearer token itself, by exchanging an identity token from your platform through a federation rule whose OAuth scope is `org:admin`. It exchanges again shortly before the access token expires, fetching a fresh identity token each time, so long applies keep working and an identity token is never presented twice: the exchange accepts an assertion carrying a `jti` claim, as GitHub Actions tokens do, [only once per issuer](https://platform.claude.com/docs/en/manage-claude/wif-reference#jwt-verification).

```hcl
provider "anthropic" {
  federation = {
    organization_id    = "00000000-0000-0000-0000-000000000000"
    federation_rule_id = "fdrl_..."
    service_account_id = "svac_..."

    # One identity token source:
    identity_token_file = "/var/run/secrets/anthropic.com/token"
    # identity_token_command = ["az", "account", "get-access-token", "--resource", "<app-client-id>", "--query", "accessToken", "-o", "tsv"]
    # identity_token = "eyJ..."
  }
}
```

- `identity_token_file` is re-read on every exchange, for tokens a platform rotates on disk. The platform must have rotated the file by the next exchange: if it still holds a token with a `jti` the exchange has already accepted, that exchange fails with `jti_reused`. Two federated provider blocks (this one and the `tunnels` alias of [`anthropic_tunnel`](resources/tunnel), for instance) each exchange a token in the same run, so they need two token sources, such as two projected tokens at different paths.
- `identity_token_command` runs a program on every exchange and reads the token from its stdout. Use it for tokens fetched from a CLI or an endpoint. The program is run directly, not through a shell, so a pipe or `$VARIABLE` expansion needs the shell as the program: `["sh", "-c", "..."]`.
- `identity_token` is a literal and cannot be refreshed.

The command is stopped after 30 seconds. Its stderr is not shown in the error, since a failing CLI may echo the token there (`curl -v`, `az --debug`, `set -x`); it is logged at `TF_LOG=DEBUG`.

Give the rule a `token_lifetime_seconds` well above 120 (the default, 3600, is fine). The SDK refreshes within the last 120 seconds of an access token's life, so with a shorter lifetime every request refreshes, and runs the identity source, which can hit the identity provider's rate limit on a large plan.

Every attribute falls back to the environment variable the Anthropic SDKs read for their own federation (`ANTHROPIC_ORGANIZATION_ID`, `ANTHROPIC_FEDERATION_RULE_ID`, `ANTHROPIC_SERVICE_ACCOUNT_ID`, `ANTHROPIC_WORKSPACE_ID`, `ANTHROPIC_IDENTITY_TOKEN_FILE`, `ANTHROPIC_IDENTITY_TOKEN`), so `federation = {}` with those exported is enough. The variables alone do nothing without the block: other tools in the same job often export them, and they must not change the provider's credential behind your back. `federation` conflicts with `auth_token`. An exported `ANTHROPIC_AUTH_TOKEN` is ignored, with a warning: the block wins, as configuration does over the environment everywhere else in the provider, although the Anthropic SDKs rank the variable above their own federation. Only the block with `federation` ignores it: a provider block with neither `federation` nor `auth_token` still uses the variable, so with an `org:admin` block fed by `ANTHROPIC_AUTH_TOKEN` next to a federated tunnels alias, the warning on the alias is expected and the variable must stay set.

### Workload Identity Federation for the standard client (`api_federation`)

The same exchange, against a rule whose OAuth scope is `workspace:developer`, yields a workspace-scoped token that backs the standard client in place of `api_key`: every standard resource and data source (agents, skills, environments, vaults, memory stores, files, deployments, messages...) then runs on a token minted from the workload's own identity, and the pipeline stores no API key: the [WIF reference](https://platform.claude.com/docs/en/manage-claude/wif-reference) gives `workspace:developer` the access of a workspace API key (Messages, Models, Managed Agents, Files, Skills). A `workspace:inference` rule covers Messages and Models only, so it fits a configuration limited to `anthropic_message` and `anthropic_count_tokens`; any other endpoint answers 403. The `api_federation` block takes the same attributes and environment variables as `federation`. In GitHub Actions, with the IDs exported as in the [guide's workload section](guides/workload_identity_federation#4-how-the-workload-consumes-the-rule), the configuration fetches a fresh identity token per exchange:

```hcl
provider "anthropic" {
  # ANTHROPIC_ORGANIZATION_ID, ANTHROPIC_FEDERATION_RULE_ID and
  # ANTHROPIC_SERVICE_ACCOUNT_ID fill the rest.
  api_federation = {
    identity_token_command = [
      "sh", "-c",
      "curl -sSf --max-time 20 -H \"Authorization: Bearer $ACTIONS_ID_TOKEN_REQUEST_TOKEN\" \"$ACTIONS_ID_TOKEN_REQUEST_URL&audience=https://api.anthropic.com\" | jq -r .value",
    ]
  }
}
```

A GitHub token carries a `jti`, which the exchange accepts once, and a single `terraform apply` exchanges at least twice: Terraform configures the provider once for the plan and again for the apply, and each exchanges on its own. A token written once to `ANTHROPIC_IDENTITY_TOKEN_FILE` therefore passes the plan and fails the apply with `jti_reused`. `api_federation = {}` filled entirely from the environment fits only an identity token the platform rotates on disk before the next exchange, or one without a `jti`.

- **It replaces `api_key`.** Configuring both is an error, and an exported `ANTHROPIC_API_KEY` is ignored with a warning, as `federation` does with `auth_token`. Like every first-party credential, it conflicts with the `aws` and `google_cloud` blocks.
- **The token is scoped to one workspace at exchange time**, and the `anthropic-workspace-id` header does not apply to it, so the provider never sends that header on a federated standard client. The workspace is `api_federation.workspace_id`, else the provider-level `workspace_id`, else `ANTHROPIC_WORKSPACE_ID` (an empty attribute counts as unset); the two attributes must name the same workspace ID when both are set. A rule enabled for a single workspace needs none of them. One workspace per provider alias, as with an identity-linked key.
- **A rule carries a single scope**, so managing both WIF (`org:admin`) and the workspace's resources from one configuration takes two rules and both blocks: `federation` for the admin endpoints, `api_federation` for everything else; the same rule in both is rejected at plan time. The same holds for a tunnels alias, whose `federation` block carries a `workspace:manage_tunnels` rule. Each block exchanges on its own, so an identity token carrying a `jti` (GitHub Actions, Kubernetes, Entra) must be fetched fresh for each: give both blocks an `identity_token_command`, or distinct files. One file, or `ANTHROPIC_IDENTITY_TOKEN_FILE` filling both blocks, presents the same assertion twice and the second exchange fails with `jti_reused`; the provider warns at plan time when both blocks read the same file or literal.
- The Admin API needs no block of its own: without an `admin_api_key`, the `federation` block's `org:admin` token serves its Claude Console endpoints, spend limits excepted.

Everything said of `federation` applies: the identity token source is re-read or re-run per exchange, the block alone enables it (the environment variables never do), and every attribute must be known at plan time.

### `ant` CLI login (`cli`)

~> **Experimental** (see [Stability](#stability)). This block depends on the `ant` CLI's profile and credentials layout, read through the Anthropic Go SDK's `config` package. If Anthropic changes `ant` or that package, the block may have to change or be removed in a minor release rather than wait for the next major version.

On an operator's workstation, the provider can use the `org:admin` login that the [`ant` CLI](https://platform.claude.com/docs/en/cli-sdks-libraries/cli/quickstart) stores, and refresh it with the profile's refresh token, so an apply never outlives the login:

```bash
ant auth login --profile admin --scope "org:admin"
```

```hcl
provider "anthropic" {
  cli = {
    profile = "admin"
    # Or, with no profile named, find the one org:admin login for:
    # organization_id = "00000000-0000-0000-0000-000000000000"
  }
}
```

The `cli` block is a fallback. It is used only when neither `auth_token` (or `ANTHROPIC_AUTH_TOKEN`) nor `federation` supplies the token, so one configuration can carry both: CI provides its token and never reads a profile, and an operator without one uses their own login. An `auth_token` unknown at plan time counts as supplied. An exported `ANTHROPIC_AUTH_TOKEN` wins too, so unset it when switching to `cli`; the provider logs that the block was skipped.

- The profile is `profile`, else `ANTHROPIC_PROFILE`. With neither set, the provider looks among the usable `user_oauth` profiles with the `org:admin` scope for the one whose login is for `organization_id` (else `ANTHROPIC_ORGANIZATION_ID`). Finding none or several is an error: name the profile when several `org:admin` logins of the same organization exist. The workspace picked at login, if any, plays no part: an `org:admin` token is organization-wide whatever the profile records.
- A profile without the `org:admin` scope is an error when it comes from `ANTHROPIC_PROFILE`, which is usually an everyday login exported for other tools, and only a warning when `profile` names it.
- Each attribute must be known at plan time; an unknown one is an error rather than a fallback to the environment.
- The profile must be logged in, and an expired login must be refreshable; otherwise the error names the `ant auth login` command to run. Its credentials file must be a regular file that only its owner can read (`chmod 600`), as the SDK refuses any other on every request.
- Use one `cli` block per profile, and avoid running `ant` against that profile during an apply: each process refreshes the login on its own, and two refreshes of the same login within its last 30 seconds may invalidate each other.
- A profile whose host differs from the provider's is rejected: the profile's `base_url`, else production, must match `ANTHROPIC_BASE_URL`, else production. So an `ANTHROPIC_BASE_URL` exported for another tool, such as an LLM gateway, never receives a production login and its refresh token. The profile's `workspace_id` is never sent: an `org:admin` token is organization-wide.

Without a `cli` block, profiles under `~/.config/anthropic` are ignored: each client is built from the credential resolved above and nothing else, so a profile left active by `ant auth login` can never redirect a request to another base URL or scope it to another workspace behind your back.

~> **Warning**: Never hardcode API keys in your Terraform configuration files.
Use environment variables or a secrets manager instead.

## Cloud platforms

Anthropic also serves the Claude API through cloud gateways, each in front of an Anthropic organization of its own: an existing organization cannot be converted, and API keys, workspaces and Console settings do not carry over. A platform block makes a provider configuration, the default one or an alias, manage such an organization instead of one on the Claude API. Amazon Bedrock, Claude Models on Google Cloud (Google managed, on Vertex AI) and Microsoft Foundry serve the Messages API only, with no organization to manage, so this provider does not cover them.

~> **Experimental** (see [Stability](#stability)). Claude Platform on AWS and Claude Models on Google Cloud support is experimental: it relies on the Anthropic SDK's clients for these platforms, which Anthropic labels beta, so the blocks may change in a minor release, and its verification against the real gateways is still partial on AWS and limited to offline tests on Google Cloud. Each plan or apply with an `aws` or `google_cloud` block prints a warning saying so. Please [open an issue](https://github.com/ippontech/terraform-provider-anthropic/issues) to report what works and what does not.

The [Claude Platform on AWS](guides/claude_platform_on_aws#7-what-is-not-verified) and [Claude Models on Google Cloud](guides/claude_models_on_google_cloud#5-what-is-not-verified) guides list what is verified and what is not.

### Claude Platform on AWS (`aws`)

[Claude Platform on AWS](https://platform.claude.com/docs/en/build-with-claude/claude-platform-on-aws) serves the API through `https://aws-external-anthropic.<region>.api.aws`, authenticated by AWS:

```hcl
provider "anthropic" {
  alias        = "aws_us_west_2"
  workspace_id = "wrkspc_01..."

  aws = {
    region  = "us-west-2"
    profile = "platform-admin"
  }
}
```

- Setting the block selects the platform. `AWS_REGION`, `AWS_DEFAULT_REGION`, `ANTHROPIC_AWS_API_KEY`, `ANTHROPIC_AWS_WORKSPACE_ID` and `ANTHROPIC_AWS_BASE_URL` fill its attributes but never select it on their own: CI jobs export them for other tools.
- `assume_role` assumes an IAM role with the credentials the block resolves to (`profile`, `access_key`/`secret_key`, `shared_config_files` or the default chain), as the AWS provider's `assume_role` does, and signs requests with the role's temporary credentials: use it when the identity a run starts with, such as an HCP Terraform workload identity role, is not in the account that holds the workspace. It takes `role_arn` (required), `session_name` (default `terraform-provider-anthropic`), `external_id` and `duration` (`"15m"` to `"12h"`, default `"1h"`). The credentials are not refreshed, and AWS refuses a `duration` over one hour for a role assumed from another role's credentials (role chaining), so such an apply must finish within one hour. `shared_config_files` names the AWS configuration files to read the starting credentials from, and only them: the profile is `profile` or else `default`, and `~/.aws/credentials`, `AWS_PROFILE` and credentials in the environment are not read (a profile without credentials of its own still falls back to ECS container credentials or EC2 instance metadata). With HCP Terraform dynamic credentials, pass the `shared_config_file` path of the `tfc_aws_dynamic_credentials` variable, as HashiCorp documents for additional provider configurations. The list must name at least one file, and each file must exist and be readable. Their credentials are not refreshed either: an apply must finish within their lifetime (less than 5 minutes left fails), and a profile that assumes a role should set `duration_seconds`. Both conflict with `api_key`, and an exported `ANTHROPIC_AWS_API_KEY` is not used with either.
- Requests are signed with AWS SigV4 (service `aws-external-anthropic`), with the credentials of `access_key`/`secret_key` (and `session_token` for temporary ones), of a named `profile`, or of the AWS default credential chain (environment, shared files, SSO, web identity, ECS, EC2 instance metadata), resolved when the provider is configured. Static credentials are not refreshed: for a long apply, prefer `profile` or the default chain without `assume_role` and `shared_config_files`, which the SDK client refreshes; with either of those, the credentials are resolved once and not refreshed either. Instead of signing, `api_key` sends a Claude Platform on AWS API key, as `x-api-key`; its principal needs the `aws-external-anthropic:CallWithBearerToken` action. `ANTHROPIC_AWS_API_KEY` fills `api_key` only when the block sets no credential of its own (`api_key`, `access_key`, `profile`, `shared_config_files` or `assume_role`), and is then used before the default credential chain. Verified against the real gateway with short-term keys from AWS's token generator: the gateway accepts them as `x-api-key` (and as `Authorization: Bearer`), and CloudTrail logs each call under the IAM identity that minted the key, with the same event names as with SigV4, so the same IAM permissions apply. Long-term API keys generated in the AWS Console are not verified: the gateway has rejected them, with plain `curl` as well, and the cause is under investigation with AWS Support.
- `workspace_id` is required: the gateway needs the `anthropic-workspace-id` header on every inference and resource request. It is not sent on Admin API requests, which do not require it. With the `aws` block it is read from `ANTHROPIC_AWS_WORKSPACE_ID`, never from `ANTHROPIC_WORKSPACE_ID`. A configuration that only manages workspaces needs one too: any workspace of the same region.
- A workspace is bound to the region of the endpoint it was created through and is reachable there only, so use one provider alias per region and workspace.
- `aws` conflicts with `api_key`, `admin_api_key`, `auth_token`, `federation`, `api_federation`, `cli` and `google_cloud`. `ANTHROPIC_API_KEY`, `ANTHROPIC_ADMIN_API_KEY`, `ANTHROPIC_AUTH_TOKEN`, `ANTHROPIC_BASE_URL` and `ANTHROPIC_WORKSPACE_ID` are not read: no first-party credential is valid on this platform.
- `base_url` (or `ANTHROPIC_AWS_BASE_URL`) replaces the regional endpoint, with an AWS PrivateLink endpoint for instance. User information in it (`user:password@`) is taken out of the request URLs, which error messages repeat, and sent as a Basic `Authorization` header, which a SigV4 signature replaces.
- Every AWS account must enable outbound web identity federation once (`aws iam enable-outbound-web-identity-federation`) before its first request; until then every request fails with `Outbound web identity federation is disabled for your account`.

### Claude Models on Google Cloud (`google_cloud`)

[Claude Models on Google Cloud (Anthropic managed)](https://platform.claude.com/docs/en/build-with-claude/claude-models-on-google-cloud/anthropic-managed) serves the API through `https://claude.googleapis.com/v1/projects/<project>/locations/global/...`, authenticated by Google Cloud:

```hcl
provider "anthropic" {
  alias        = "gc_prod"
  workspace_id = "wrkspc_01..."

  google_cloud = {
    project = "my-project"
  }
}
```

- Setting the block selects the platform. `ANTHROPIC_GOOGLE_CLOUD_PROJECT`, `GOOGLE_CLOUD_PROJECT`, `ANTHROPIC_GOOGLE_CLOUD_LOCATION`, `ANTHROPIC_GOOGLE_CLOUD_WORKSPACE_ID` and `ANTHROPIC_GOOGLE_CLOUD_BASE_URL` fill its attributes but never select it on their own.
- Requests carry a Google OAuth 2.0 access token with the `cloud-platform` scope, as `Authorization: Bearer`. It comes from `credentials` (the contents of a service account key, authorized user, external account or impersonated service account file, refreshed as needed), from `access_token` (not refreshed: about one hour), or else from Application Default Credentials (`GOOGLE_APPLICATION_CREDENTIALS`, which must name a file of one of these types, `gcloud auth application-default login`, the metadata server of a workload on Google Cloud). The identity needs `roles/claude.user` on the project, or `roles/claude.admin` for the organization routes.
- `project` falls back to the variables above, then to the project of the credentials when they carry one. `location` defaults to `global`, which the documentation recommends.
- `workspace_id` goes into the request URL, never into a header (the gateway rejects `anthropic-workspace-id`). With the `google_cloud` block it is read from `ANTHROPIC_GOOGLE_CLOUD_WORKSPACE_ID`, never from `ANTHROPIC_WORKSPACE_ID`. It may be left unset only for a configuration limited to organization routes (the external key types): then every type that calls workspace routes fails at plan, or at apply for a data source that Terraform reads only then. Workspaces are created in the Claude Console (Settings > Workspaces), where their IDs are shown.
- `google_cloud` conflicts with `api_key`, `admin_api_key`, `auth_token`, `federation`, `api_federation`, `cli` and `aws`, and the first-party variables are not read.
- `base_url` (or `ANTHROPIC_GOOGLE_CLOUD_BASE_URL`) replaces both derived endpoints, so every route, organization routes included, goes to it. User information in it (`user:password@`) is dropped from the request URLs: every request carries the Google token, which net/http already sent in its place.

The [Claude Platform on AWS](guides/claude_platform_on_aws) and [Claude Models on Google Cloud](guides/claude_models_on_google_cloud) guides cover the cloud-side setup: IAM permissions, roles, keys and credentials.

### Availability by platform

Every resource and data source works on the Claude API. On a cloud platform, a type the gateway does not serve fails with an error naming the platform, before it sends any request. It fails at plan, except a data source that Terraform reads only at apply, as it does when an argument is known only then (the ID of a resource created in the same run, for instance): that data source fails at apply, so nothing that depends on it changes, but other objects of the same apply may be created. An unverified type is allowed. Types missing from this table are supported on every platform.

<!-- platform-availability:start -->

| Type | Kind | Claude Platform on AWS | Claude Models on Google Cloud (Anthropic managed) |
|---|---|---|---|
| `anthropic_api_key` | resource, data source | Unavailable | Unavailable |
| `anthropic_api_keys` | data source | Unavailable | Unavailable |
| `anthropic_compliance_settings` | resource | Unavailable | Unavailable |
| `anthropic_federation_issuer` | resource, data source | Unavailable | Unavailable |
| `anthropic_federation_issuers` | data source | Unavailable | Unavailable |
| `anthropic_federation_rule` | resource, data source | Unavailable | Unavailable |
| `anthropic_federation_rule_workspace` | resource | Unavailable | Unavailable |
| `anthropic_federation_rule_workspaces` | data source | Unavailable | Unavailable |
| `anthropic_federation_rules` | data source | Unavailable | Unavailable |
| `anthropic_invite` | resource, data source | Unavailable | Unavailable |
| `anthropic_invites` | data source | Unavailable | Unavailable |
| `anthropic_organization` | data source | Unavailable | Unavailable |
| `anthropic_organization_member` | resource, data source | Unavailable | Unavailable |
| `anthropic_organization_members` | data source | Unavailable | Unavailable |
| `anthropic_organization_webhook` | resource | Unavailable | Unavailable |
| `anthropic_plugin` | resource, data source | Unavailable | Unavailable |
| `anthropic_plugin_installation_setting` | resource | Unavailable | Unavailable |
| `anthropic_plugin_marketplace` | data source | Unavailable | Unavailable |
| `anthropic_plugin_marketplace_settings` | resource | Unavailable | Unavailable |
| `anthropic_plugin_marketplaces` | data source | Unavailable | Unavailable |
| `anthropic_plugin_version` | resource | Unavailable | Unavailable |
| `anthropic_plugin_versions` | data source | Unavailable | Unavailable |
| `anthropic_plugins` | data source | Unavailable | Unavailable |
| `anthropic_rbac_group` | resource, data source | Unavailable | Unavailable |
| `anthropic_rbac_group_member` | resource | Unavailable | Unavailable |
| `anthropic_rbac_groups` | data source | Unavailable | Unavailable |
| `anthropic_service_account` | resource, data source | Unavailable | Unavailable |
| `anthropic_service_account_workspace` | resource | Unavailable | Unavailable |
| `anthropic_service_account_workspaces` | data source | Unavailable | Unavailable |
| `anthropic_service_accounts` | data source | Unavailable | Unavailable |
| `anthropic_spend_limit` | resource | Unavailable | Unavailable |
| `anthropic_telemetry_destination` | resource | Supported | Unavailable |
| `anthropic_tunnel` | resource, data source | Unavailable | Unavailable |
| `anthropic_tunnel_certificate` | resource | Unavailable | Unavailable |
| `anthropic_tunnel_certificates` | data source | Unavailable | Unavailable |
| `anthropic_tunnels` | data source | Unavailable | Unavailable |
| `anthropic_user_profile` | resource, data source | Supported | Unverified |
| `anthropic_user_profiles` | data source | Supported | Unverified |
| `anthropic_webhook` | resource | Supported | Unavailable |
| `anthropic_workspace` | resource, data source | Supported | Unavailable |
| `anthropic_workspace_member` | resource, data source | Unavailable | Unavailable |
| `anthropic_workspace_members` | data source | Unavailable | Unavailable |
| `anthropic_workspace_rate_limit` | resource | Unavailable | Unavailable |
| `anthropic_workspace_rate_limits` | data source | Unavailable | Unavailable |
| `anthropic_workspaces` | data source | Supported | Unavailable |

<!-- platform-availability:end -->

On Claude Platform on AWS, the gateway serves only the workspace, external key and telemetry destination routes of the Admin API: AWS IAM manages organization and workspace membership, and API keys are generated in the AWS Console. It accepts no OAuth token, so neither Workload Identity Federation nor MCP tunnels apply. Scheduled deployments are served, though the gateway's route table does not list them; their agent needs an `aws_role` execution identity (see `anthropic_deployment`).

On Claude Models on Google Cloud, the gateway serves the external key routes of the Admin API, but no workspace, member, invite, API key, rate limit, organization webhook, telemetry destination or organization route: workspaces are managed in the Claude Console. Google Cloud IAM controls access, and there are no API keys or Anthropic OAuth tokens, so neither Workload Identity Federation nor MCP tunnels apply. User profiles are absent from the platform's documentation, hence unverified; workspace webhooks (`anthropic_webhook`) are unavailable, since the webhooks page lists the Claude API and Claude Platform on AWS only.

On a platform, a `404` counts as "deleted outside Terraform" only when its body is the Claude API's own `not_found_error`. Any other 404, such as a gateway refusing a route it does not serve, fails the operation and keeps the object in state: on Claude Platform on AWS such a 404 has an empty body. A `403` from AWS IAM has the Claude API's error shape (`permission_error`) and names the action that was denied.

## Cost considerations

~> **Warning**: Some resources call billable Anthropic APIs at `terraform apply` time and can generate unbounded variable cost. `anthropic_message` consumes tokens on every apply, and Managed Agents / Skills (created via `anthropic_agent`, `anthropic_environment`, `anthropic_skill`, `anthropic_skill_version`) are free to manage but billable when invoked at runtime. Combining these with `count`/`for_each` over a large input set, or omitting `max_tokens`, can produce a single apply that costs significantly more than expected.

Each per-resource doc page lists its cost profile in an **API / Auth / Beta header / Cost** header block. Review it before scaling apply-time inference across many instances, and prefer setting an explicit `max_tokens` on every `anthropic_message`.

## Example Usage

```hcl
terraform {
  required_version = ">= 1.0"

  required_providers {
    anthropic = {
      source  = "registry.terraform.io/ippontech/anthropic"
      version = "~> 1.0"
    }
  }
}

provider "anthropic" {}
```

<!-- schema generated by tfplugindocs -->
## Schema

### Optional

- `admin_api_key` (String, Sensitive) The key for the Admin API's organization management endpoints (workspaces and their members, workspace rate limits, API keys, the organization, organization members and invites): a Claude Console Admin API key (`sk-ant-admin01-...`), a Claude Enterprise Admin API key with scopes (`sk-ant-api01-...`, members, invites, RBAC groups, spend limits, plugins and plugin marketplaces only), or a personal or service account key not scoped to a workspace. Sent in the `x-api-key` header. Can also be set via the ANTHROPIC_ADMIN_API_KEY environment variable. Unset, an org:admin bearer token (`auth_token`, `federation` or `cli`) serves these endpoints in its place for a Claude Console organization; plugins, RBAC groups and spend limits always need the key. Set, by the argument or the variable, the key wins over the bearer token: the provider warns when the variable outranks a bearer token configured in the provider block.
- `api_federation` (Attributes) Obtain the standard client's credential through Workload Identity Federation instead of `api_key`, from a federation rule whose OAuth scope is `workspace:developer`. The exchange is the same as for `federation`, with the same attributes and environment variables, and the minted token backs every standard resource and data source (agents, skills, environments, vaults, memory stores, files, messages...), so a workload manages its workspace with no stored API key: the Anthropic docs give that scope the access of a workspace API key. A `workspace:inference` rule covers Messages and Models only, so it fits a configuration limited to `anthropic_message` and `anthropic_count_tokens`; anything else answers 403. Conflicts with `api_key`; an exported ANTHROPIC_API_KEY is ignored, with a warning. The token is scoped to one workspace at exchange time: the provider-level `workspace_id` selects it when `api_federation.workspace_id` is unset or empty, and the two must agree, as written, when both are set; no `anthropic-workspace-id` header is sent. (see [below for nested schema](#nestedatt--api_federation))
- `api_key` (String, Sensitive) The Anthropic API key. Can also be set via the ANTHROPIC_API_KEY environment variable.
- `auth_token` (String, Sensitive) An org:admin OAuth bearer token (`sk-ant-oat01-...`) for endpoints that reject API keys, such as the Workload Identity Federation admin endpoints, and for the Claude Console organization endpoints when admin_api_key is unset (plugins, RBAC groups and spend limits excepted), or a workspace:manage_tunnels one for MCP tunnels (configure each in its own, aliased provider block). Can also be set via the ANTHROPIC_AUTH_TOKEN environment variable.
- `aws` (Attributes) **Experimental.** Reach Claude Platform on AWS instead of the Claude API: the provider configuration (the default one or an alias) then manages the Anthropic organization tied to an AWS account, through the aws-external-anthropic gateway of one AWS region. Setting the block is what selects the platform; the AWS and ANTHROPIC_AWS_* environment variables only fill its attributes. Conflicts with api_key, admin_api_key, auth_token, federation, api_federation, cli and google_cloud, and the ANTHROPIC_API_KEY, ANTHROPIC_ADMIN_API_KEY, ANTHROPIC_AUTH_TOKEN and ANTHROPIC_BASE_URL variables are ignored: no first-party credential is valid there. workspace_id is required. Requests are signed with AWS SigV4 (service aws-external-anthropic), with credentials from access_key/secret_key, profile, shared_config_files or the AWS default chain, or with those of the role assume_role assumes with them, unless api_key is set. A type the gateway does not serve fails at plan, or at apply for a data source that Terraform reads only then. Support for this platform is experimental: it rests on the SDK's beta AWS client, may change in a minor release, is verified mostly with offline tests, and the provider prints a warning saying so. (see [below for nested schema](#nestedatt--aws))
- `cli` (Attributes) Experimental: may change or be removed in a minor release if the `ant` CLI's profile layout changes. Obtain the org:admin OAuth bearer token from a profile written by `ant auth login`, refreshing it with the profile's refresh token. Used only when neither `auth_token` nor `federation` supplies the token, so the same configuration runs locally as the operator and in CI as a workload. Without `profile`, the provider looks for the one org:admin profile that matches `organization_id`. Without an admin key (`admin_api_key` or ANTHROPIC_ADMIN_API_KEY), the token also serves the Claude Console organization endpoints, plugins, RBAC groups and spend limits excepted; with one, the key wins, with a warning when it comes from the variable. (see [below for nested schema](#nestedatt--cli))
- `federation` (Attributes) Obtain the org:admin OAuth bearer token through Workload Identity Federation instead of `auth_token`, or the workspace:manage_tunnels one for MCP tunnels: the federation rule's scope decides which. The provider exchanges an identity token from your platform (a CI OIDC token, a Kubernetes projected service account token, an Entra token...) for an Anthropic access token, and exchanges again before it expires, fetching a fresh identity token each time. Every attribute falls back to the environment variable the Anthropic SDKs read. Conflicts with `auth_token`; an exported ANTHROPIC_AUTH_TOKEN is ignored, with a warning. Without an admin key (`admin_api_key` or ANTHROPIC_ADMIN_API_KEY), the org:admin token also serves the Claude Console organization endpoints, plugins, RBAC groups and spend limits excepted; with one, the key wins, with a warning when it comes from the variable. Give the federation rule a `token_lifetime_seconds` well above 120: the SDK refreshes within the last 120 seconds of a token's life, so a shorter lifetime refreshes, and fetches an identity token, on nearly every request. (see [below for nested schema](#nestedatt--federation))
- `google_cloud` (Attributes) **Experimental.** Reach Claude Models on Google Cloud (Anthropic managed) instead of the Claude API: the provider configuration (the default one or an alias) then manages the Anthropic organization tied to a Google Cloud project, through claude.googleapis.com. Setting the block is what selects the platform; the ANTHROPIC_GOOGLE_CLOUD_* and GOOGLE_CLOUD_PROJECT environment variables only fill its attributes. Conflicts with api_key, admin_api_key, auth_token, federation, api_federation, cli and aws, and the first-party ANTHROPIC_* variables are ignored. Requests carry a Google access token (cloud-platform scope) from credentials, access_token or Application Default Credentials. workspace_id goes into the request URL, never into a header, and may be left unset only for a configuration limited to organization routes. A type the gateway does not serve fails at plan, or at apply for a data source that Terraform reads only then. Support for this platform is experimental: it rests on the SDK's beta Google Cloud client, may change in a minor release, is verified with offline tests only, and the provider prints a warning saying so. (see [below for nested schema](#nestedatt--google_cloud))
- `workspace_id` (String) Workspace (`wrkspc_...`) the standard client acts in. With `api_key`, it is sent as the `anthropic-workspace-id` header on every request of the standard client: required with a personal or service account key that is not scoped to a single workspace; must be left unset with a single-workspace key, which the API rejects with a 404 when the header names any workspace, its own included. With `api_federation`, it scopes the token at exchange time instead (same as `api_federation.workspace_id`, which must agree with it when both are set), and no header is sent. Not sent on the Admin API or the org:admin OAuth client, which select their workspace otherwise. Has no environment fallback: ANTHROPIC_WORKSPACE_ID is read by `federation.workspace_id` and `api_federation.workspace_id` only. With the aws block: required, sent on every request except the Admin API ones, and read from ANTHROPIC_AWS_WORKSPACE_ID when unset. With the google_cloud block: part of the request URL, never a header, required except for a configuration limited to organization routes, and read from ANTHROPIC_GOOGLE_CLOUD_WORKSPACE_ID when unset.

<a id="nestedatt--api_federation"></a>
### Nested Schema for `api_federation`

Optional:

- `federation_rule_id` (String) Federation rule (`fdrl_...`) to exchange against. Can also be set via the ANTHROPIC_FEDERATION_RULE_ID environment variable.
- `identity_token` (String, Sensitive) A literal identity token (JWT). It cannot be refreshed, so applies that outlive it fail; prefer `identity_token_file` or `identity_token_command`. Can also be set via the ANTHROPIC_IDENTITY_TOKEN environment variable.
- `identity_token_command` (List of String) Command (program and arguments) that prints an identity token on stdout. The program is run directly, not through a shell: for a pipe or `$VARIABLE` expansion, make the shell the program (`["sh", "-c", "..."]`). It runs on every exchange, so short-lived tokens, and tokens with a `jti` claim that the exchange accepts only once, are fetched fresh each time. It is stopped after 30 seconds. Its stderr is not shown in diagnostics, since a failing CLI may echo the token there; it is logged at TF_LOG=DEBUG.
- `identity_token_file` (String) Path to a file holding the identity token, re-read on every exchange so a rotating file (such as a Kubernetes projected token) stays current. The file must have been rotated by the next exchange if its token carries a `jti`, which the exchange accepts only once. Can also be set via the ANTHROPIC_IDENTITY_TOKEN_FILE environment variable.
- `organization_id` (String) UUID of the Anthropic organization. Can also be set via the ANTHROPIC_ORGANIZATION_ID environment variable.
- `service_account_id` (String) Service account (`svac_...`) the rule targets; the exchange fails if the rule targets another. Can also be set via the ANTHROPIC_SERVICE_ACCOUNT_ID environment variable.
- `workspace_id` (String) Workspace (`wrkspc_...`) to scope the token to at exchange time. Required only when the rule is enabled for more than one workspace. Falls back to the provider-level `workspace_id`, then to the ANTHROPIC_WORKSPACE_ID environment variable, which the SDKs' own federation reads the same way.


<a id="nestedatt--aws"></a>
### Nested Schema for `aws`

Optional:

- `access_key` (String) AWS access key ID for SigV4. Requires secret_key; conflicts with profile, api_key and shared_config_files.
- `api_key` (String, Sensitive) Claude Platform on AWS API key, sent as x-api-key instead of a SigV4 signature: a short-term key from AWS's token generator, verified against the real gateway, or a long-term key generated in the AWS Console (Claude Platform on AWS > API keys), not verified yet. The principal needs the aws-external-anthropic:CallWithBearerToken action. Not a Claude Console key. Conflicts with profile, access_key, shared_config_files and assume_role. Can also be set via the ANTHROPIC_AWS_API_KEY environment variable, which is only read when the block sets none of api_key, profile, access_key, shared_config_files and assume_role.
- `assume_role` (Attributes) IAM role to assume with the credentials resolved from profile, access_key/secret_key, shared_config_files or the AWS default chain, as the AWS provider's assume_role does. Requests are then signed with the role's temporary credentials. Use it when the identity the run starts with (for instance an HCP Terraform workload identity role) is not in the account that holds the workspace. Conflicts with api_key. The role's credentials are resolved once and not refreshed: an apply must finish within duration, and within one hour when the starting credentials are themselves a role's (role chaining), which AWS caps at one hour, refusing a longer duration; a longer apply fails mid-run with an expired token. (see [below for nested schema](#nestedatt--aws--assume_role))
- `base_url` (String) Gateway base URL, in place of the one derived from region (an AWS PrivateLink endpoint, for instance). Can also be set via the ANTHROPIC_AWS_BASE_URL environment variable; ANTHROPIC_BASE_URL is not read. User information (user:password@) is sent as a Basic Authorization header and kept out of error messages.
- `profile` (String) Named profile of the AWS shared configuration files to take credentials from (SSO, credential_process and role assumption included): a profile of shared_config_files when set. With assume_role, the role is assumed with them. Conflicts with access_key and api_key. When the block sets none of profile, access_key, api_key, shared_config_files and assume_role, an exported ANTHROPIC_AWS_API_KEY is used, or else the AWS default credential chain.
- `region` (String) AWS region of the gateway endpoint (https://aws-external-anthropic.<region>.api.aws) and of the SigV4 signature. A workspace is bound to the region it was created in and is reachable only there, so use one provider alias per region. Can also be set via the AWS_REGION or AWS_DEFAULT_REGION environment variable.
- `secret_key` (String, Sensitive) AWS secret access key, with access_key.
- `session_token` (String, Sensitive) AWS session token of temporary credentials, with access_key and secret_key. Static credentials are not refreshed: for a long apply prefer profile or the default chain without shared_config_files and assume_role, which the SDK client refreshes. With either of those, the credentials are resolved once and not refreshed either.
- `shared_config_files` (List of String) Paths of AWS shared configuration files to take credentials from, from profile or else the default profile; with assume_role, the role is assumed with them. They are the only shared configuration read: ~/.aws/config, ~/.aws/credentials, AWS_CONFIG_FILE, AWS_SHARED_CREDENTIALS_FILE and AWS_PROFILE are not, nor are credentials in the environment (AWS_ACCESS_KEY_ID, AWS_WEB_IDENTITY_TOKEN_FILE) unless the profile's credential_source says so; a profile without credentials of its own still falls back, as in the AWS SDK, to ECS container credentials or the EC2 instance metadata service. The list must name at least one file, and each file must exist and be readable; a leading ~/ (or ~\ on Windows) is the home directory. With HCP Terraform dynamic credentials, pass the shared_config_file path of the tfc_aws_dynamic_credentials variable, which HashiCorp documents for additional provider configurations. The credentials are resolved once and not refreshed: an apply must finish within their lifetime, Configure fails when less than 5 minutes are left, and a profile that assumes a role should set duration_seconds (the AWS SDK otherwise asks for 15 minutes). Conflicts with api_key and access_key.

<a id="nestedatt--aws--assume_role"></a>
### Nested Schema for `aws.assume_role`

Required:

- `role_arn` (String) ARN of the IAM role to assume, arn:<partition>:iam::<account-id>:role/<name>.

Optional:

- `duration` (String) Duration of the role session, as a duration string such as "1h" or "45m", from 15m to 12h and within the maximum session duration of the role. Defaults to 1h. AWS refuses a duration over 1h for a role assumed from another role's credentials (role chaining), whatever the role allows: the assume role call then fails.
- `external_id` (String) External ID required by the trust policy of the role.
- `session_name` (String) Session name of the assumed role, shown in CloudTrail: 2 to 64 letters, digits and characters among +=,.@_-. Defaults to terraform-provider-anthropic.



<a id="nestedatt--cli"></a>
### Nested Schema for `cli`

Optional:

- `organization_id` (String) UUID of the Anthropic organization, used to find the profile when none is named. Can also be set via the ANTHROPIC_ORGANIZATION_ID environment variable.
- `profile` (String) Name of the `ant` profile to use. Can also be set via the ANTHROPIC_PROFILE environment variable.


<a id="nestedatt--federation"></a>
### Nested Schema for `federation`

Optional:

- `federation_rule_id` (String) Federation rule (`fdrl_...`) to exchange against. Can also be set via the ANTHROPIC_FEDERATION_RULE_ID environment variable.
- `identity_token` (String, Sensitive) A literal identity token (JWT). It cannot be refreshed, so applies that outlive it fail; prefer `identity_token_file` or `identity_token_command`. Can also be set via the ANTHROPIC_IDENTITY_TOKEN environment variable.
- `identity_token_command` (List of String) Command (program and arguments) that prints an identity token on stdout. The program is run directly, not through a shell: for a pipe or `$VARIABLE` expansion, make the shell the program (`["sh", "-c", "..."]`). It runs on every exchange, so short-lived tokens, and tokens with a `jti` claim that the exchange accepts only once, are fetched fresh each time. It is stopped after 30 seconds. Its stderr is not shown in diagnostics, since a failing CLI may echo the token there; it is logged at TF_LOG=DEBUG.
- `identity_token_file` (String) Path to a file holding the identity token, re-read on every exchange so a rotating file (such as a Kubernetes projected token) stays current. The file must have been rotated by the next exchange if its token carries a `jti`, which the exchange accepts only once. Can also be set via the ANTHROPIC_IDENTITY_TOKEN_FILE environment variable.
- `organization_id` (String) UUID of the Anthropic organization. Can also be set via the ANTHROPIC_ORGANIZATION_ID environment variable.
- `service_account_id` (String) Service account (`svac_...`) the rule targets; the exchange fails if the rule targets another. Can also be set via the ANTHROPIC_SERVICE_ACCOUNT_ID environment variable.
- `workspace_id` (String) Workspace (`wrkspc_...`) to scope the token to at exchange time. Required only when the rule is enabled for more than one workspace. Can also be set via the ANTHROPIC_WORKSPACE_ID environment variable, which the SDKs' own federation reads the same way.


<a id="nestedatt--google_cloud"></a>
### Nested Schema for `google_cloud`

Optional:

- `access_token` (String, Sensitive) A Google OAuth 2.0 access token with the cloud-platform scope, for instance data.google_client_config.this.access_token. It is not refreshed and typically expires after one hour, so a longer apply fails: prefer credentials or Application Default Credentials. Conflicts with credentials.
- `base_url` (String) Base URL for every route, in place of the ones derived from project, location and workspace (the workspace endpoint, and the organization endpoint for /v1/organizations routes). Can also be set via the ANTHROPIC_GOOGLE_CLOUD_BASE_URL environment variable; ANTHROPIC_BASE_URL is not read. User information (user:password@) is dropped, as the Google token always took its place, and kept out of error messages.
- `credentials` (String, Sensitive) Contents of a Google credential file: a service account key, an authorized user, an external account (Workload Identity Federation) or an impersonated service account. Tokens are refreshed as they expire. Conflicts with access_token. Without either, Application Default Credentials apply (GOOGLE_APPLICATION_CREDENTIALS, which must name a file of one of these types, gcloud's application default login, the metadata server of the workload).
- `location` (String) Gateway location. Defaults to `global`, which the documentation recommends; it does not pin where inference runs (use inference_geo for that). Can also be set via the ANTHROPIC_GOOGLE_CLOUD_LOCATION environment variable.
- `project` (String) Google Cloud project whose Anthropic organization the provider configuration manages. Can also be set via the ANTHROPIC_GOOGLE_CLOUD_PROJECT or GOOGLE_CLOUD_PROJECT environment variable; otherwise the project of the credentials, when they carry one.
