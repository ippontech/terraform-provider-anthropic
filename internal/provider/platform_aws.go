// Copyright (c) Ippon
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/anthropics/anthropic-sdk-go"
	anthropicaws "github.com/anthropics/anthropic-sdk-go/aws"
	"github.com/anthropics/anthropic-sdk-go/option"
	awssdk "github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/credentials/stscreds"
	"github.com/aws/aws-sdk-go-v2/service/sts"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"github.com/hashicorp/terraform-plugin-log/tflog"

	"github.com/ippontech/terraform-provider-anthropic/internal/platform"
)

// awsWorkspaceIDEnv is the workspace variable of Claude Platform on AWS, read
// in place of ANTHROPIC_WORKSPACE_ID when the aws block is set.
const awsWorkspaceIDEnv = "ANTHROPIC_AWS_WORKSPACE_ID"

// awsModel is the provider's aws block.
type awsModel struct {
	Region       types.String `tfsdk:"region"`
	Profile      types.String `tfsdk:"profile"`
	APIKey       types.String `tfsdk:"api_key"`
	AccessKey    types.String `tfsdk:"access_key"`
	SecretKey    types.String `tfsdk:"secret_key"`
	SessionToken types.String `tfsdk:"session_token"`
	BaseURL      types.String `tfsdk:"base_url"`

	SharedConfigFiles types.List   `tfsdk:"shared_config_files"`
	AssumeRole        types.Object `tfsdk:"assume_role"`
}

// awsAssumeRoleModel is the assume_role object of the aws block, named after
// the AWS provider's assume_role.
type awsAssumeRoleModel struct {
	RoleARN     types.String `tfsdk:"role_arn"`
	SessionName types.String `tfsdk:"session_name"`
	ExternalID  types.String `tfsdk:"external_id"`
	Duration    types.String `tfsdk:"duration"`
}

// awsRole is the role to assume on top of the resolved AWS credentials.
type awsRole struct {
	arn, sessionName, externalID string
	duration                     time.Duration
}

// awsSource says how the credentials are resolved when the block sets
// shared_config_files or assume_role: by this provider, to static credentials
// the SDK client then signs with, instead of by the SDK client's own chain.
// credentialAttribute is where a failure to resolve the starting credentials
// is reported.
type awsSource struct {
	region              string
	configFiles         []string
	role                *awsRole
	credentialAttribute path.Path
}

// awsCredentialStage is the step of resolveAWSCredentials that failed.
type awsCredentialStage int

const (
	// awsStageStartingCredentials: loading the configuration, retrieving the
	// starting credentials, or their remaining lifetime without a role.
	awsStageStartingCredentials awsCredentialStage = iota
	// awsStageAssumeRole: the AssumeRole call, its timeout included.
	awsStageAssumeRole
	// awsStageRoleCredentials: the remaining lifetime of the role's
	// credentials.
	awsStageRoleCredentials
)

// awsCredentialError is an error of resolveAWSCredentials with the stage it
// failed at, which decides the attribute the diagnostic goes to.
type awsCredentialError struct {
	stage awsCredentialStage
	err   error
}

func (e *awsCredentialError) Error() string { return e.err.Error() }
func (e *awsCredentialError) Unwrap() error { return e.err }

const (
	defaultRoleSessionName = "terraform-provider-anthropic"
	// The maximum session duration of a role is 1 to 12 hours; the API
	// accepts 15 minutes at least. The default is the most AWS allows a
	// chained role, since static credentials are not refreshed.
	defaultRoleDuration = time.Hour
	minRoleDuration     = 15 * time.Minute
	maxRoleDuration     = 12 * time.Hour
	// maxChainedRoleDuration is the longest session AWS grants a role assumed
	// from another role's credentials; it refuses a longer request.
	maxChainedRoleDuration = time.Hour

	// minCredentialLifetime is the least lifetime credentials resolved by this
	// provider must have left, since the SDK client never refreshes them. Well
	// under 15 minutes, the session a profile that assumes a role itself gets
	// by default.
	minCredentialLifetime = 5 * time.Minute
)

// assumeRoleTimeout bounds the AssumeRole call of assume_role. Configure
// passes it down, so that a test can pass a shorter one.
const assumeRoleTimeout = 2 * time.Minute

var (
	// roleSessionNamePattern is the RoleSessionName pattern of the STS API.
	roleSessionNamePattern = regexp.MustCompile(`^[\w+=,.@-]{2,64}$`)
	// roleARNPattern is the loose shape of an IAM role ARN: STS has the last
	// word, this only catches a value that cannot be one.
	roleARNPattern = regexp.MustCompile(`^arn:[^:]+:iam::\d{12}:role/.+$`)
)

func awsSchema() schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		Optional: true,
		Description: "**Experimental.** Reach Claude Platform on AWS instead of the Claude API: the provider configuration (the default one or an alias) then manages the " +
			"Anthropic organization tied to an AWS account, through the aws-external-anthropic gateway of one AWS " +
			"region. Setting the block is what selects the platform; the AWS and ANTHROPIC_AWS_* environment " +
			"variables only fill its attributes. Conflicts with api_key, admin_api_key, auth_token, federation, " +
			"api_federation, cli and google_cloud, and the ANTHROPIC_API_KEY, ANTHROPIC_ADMIN_API_KEY, ANTHROPIC_AUTH_TOKEN and " +
			"ANTHROPIC_BASE_URL variables are ignored: no first-party credential is valid there. workspace_id is " +
			"required. Requests are signed with AWS SigV4 (service aws-external-anthropic), with credentials from " +
			"access_key/secret_key, profile, shared_config_files or the AWS default chain, or with those of the role " +
			"assume_role assumes with them, unless api_key is set. A type the gateway does " +
			"not serve fails at plan, or at apply for a data source that Terraform reads only then. Support for this " +
			"platform is experimental: it rests on the SDK's beta AWS client, may change in a minor release, " +
			"is verified mostly with offline tests, and the provider prints a warning saying so.",
		Attributes: map[string]schema.Attribute{
			"region": schema.StringAttribute{
				Optional: true,
				Description: "AWS region of the gateway endpoint (https://aws-external-anthropic.<region>.api.aws) and of " +
					"the SigV4 signature. A workspace is bound to the region it was created in and is reachable only " +
					"there, so use one provider alias per region. Can also be set via the AWS_REGION or " +
					"AWS_DEFAULT_REGION environment variable.",
			},
			"profile": schema.StringAttribute{
				Optional: true,
				Description: "Named profile of the AWS shared configuration files to take credentials from (SSO, " +
					"credential_process and role assumption included): a profile of shared_config_files when set. With " +
					"assume_role, the role is assumed with them. Conflicts with access_key and api_key. When the block sets " +
					"none of profile, access_key, api_key, shared_config_files and assume_role, an exported " +
					"ANTHROPIC_AWS_API_KEY is used, or else the AWS default credential chain.",
			},
			"api_key": schema.StringAttribute{
				Optional:  true,
				Sensitive: true,
				Description: "Claude Platform on AWS API key, sent as x-api-key instead of a SigV4 signature: a short-term " +
					"key from AWS's token generator, verified against the real gateway, or a long-term key generated in the " +
					"AWS Console (Claude Platform on AWS > API keys), not verified yet. The principal needs the " +
					"aws-external-anthropic:CallWithBearerToken action. Not a Claude Console key. Conflicts with profile, " +
					"access_key, shared_config_files and assume_role. Can also be set via the ANTHROPIC_AWS_API_KEY " +
					"environment variable, which is only read when the block sets none of api_key, profile, access_key, " +
					"shared_config_files and assume_role.",
			},
			"access_key": schema.StringAttribute{
				Optional:    true,
				Description: "AWS access key ID for SigV4. Requires secret_key; conflicts with profile, api_key and shared_config_files.",
			},
			"secret_key": schema.StringAttribute{
				Optional:    true,
				Sensitive:   true,
				Description: "AWS secret access key, with access_key.",
			},
			"session_token": schema.StringAttribute{
				Optional:  true,
				Sensitive: true,
				Description: "AWS session token of temporary credentials, with access_key and secret_key. Static " +
					"credentials are not refreshed: for a long apply prefer profile or the default chain without " +
					"shared_config_files and assume_role, which the SDK client refreshes. With either of those, the " +
					"credentials are resolved once and not refreshed either.",
			},
			"shared_config_files": schema.ListAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "Paths of AWS shared configuration files to take credentials from, from profile or else the " +
					"default profile; with assume_role, the role is assumed with them. They are the only shared " +
					"configuration read: ~/.aws/config, ~/.aws/credentials, " +
					"AWS_CONFIG_FILE, AWS_SHARED_CREDENTIALS_FILE and AWS_PROFILE are not, nor are credentials in the " +
					"environment (AWS_ACCESS_KEY_ID, AWS_WEB_IDENTITY_TOKEN_FILE) unless the profile's credential_source " +
					"says so; a profile without credentials of its own still falls back, as in the AWS SDK, to ECS " +
					"container credentials or the EC2 instance metadata service. The list must name at least one file, and " +
					"each file must exist and be readable; a leading ~/ (or ~\\ on Windows) is the home directory. With HCP " +
					"Terraform dynamic credentials, pass the shared_config_file path of the tfc_aws_dynamic_credentials " +
					"variable, which HashiCorp documents for additional provider configurations. The " +
					"credentials are resolved once and not refreshed: an apply must finish within their lifetime, " +
					"Configure fails when less than 5 minutes are left, and a profile that assumes a role should set " +
					"duration_seconds (the AWS SDK otherwise asks for 15 minutes). Conflicts with api_key and access_key.",
			},
			"assume_role": schema.SingleNestedAttribute{
				Optional: true,
				Description: "IAM role to assume with the credentials resolved from profile, access_key/secret_key, " +
					"shared_config_files or the AWS default chain, as the AWS provider's assume_role does. Requests are then " +
					"signed with the role's temporary credentials. Use it when the identity the run starts with (for " +
					"instance an HCP Terraform workload identity role) is not in the account that holds the workspace. " +
					"Conflicts with api_key. The role's credentials are resolved once and not refreshed: an apply must " +
					"finish within duration, and within one hour when the starting credentials are themselves a role's " +
					"(role chaining), which AWS caps at one hour, refusing a longer duration; a longer apply fails mid-run " +
					"with an expired token.",
				Attributes: map[string]schema.Attribute{
					"role_arn": schema.StringAttribute{
						Required:    true,
						Description: "ARN of the IAM role to assume, arn:<partition>:iam::<account-id>:role/<name>.",
					},
					"session_name": schema.StringAttribute{
						Optional: true,
						Description: "Session name of the assumed role, shown in CloudTrail: 2 to 64 letters, digits " +
							"and characters among +=,.@_-. Defaults to " + defaultRoleSessionName + ".",
					},
					"external_id": schema.StringAttribute{
						Optional:    true,
						Description: "External ID required by the trust policy of the role.",
					},
					"duration": schema.StringAttribute{
						Optional: true,
						Description: "Duration of the role session, as a duration string such as \"1h\" or \"45m\", from " +
							"15m to 12h and within the maximum session duration of the role. Defaults to 1h. AWS refuses a " +
							"duration over 1h for a role assumed from another role's credentials (role chaining), whatever " +
							"the role allows: the assume role call then fails.",
					},
				},
			},
			"base_url": schema.StringAttribute{
				Optional: true,
				Description: "Gateway base URL, in place of the one derived from region (an AWS PrivateLink endpoint, " +
					"for instance). Can also be set via the ANTHROPIC_AWS_BASE_URL environment variable; ANTHROPIC_BASE_URL " +
					"is not read. User information (user:password@) is sent as a Basic Authorization header and kept out of error messages.",
			},
		},
	}
}

// configureAWS returns the SDK's client configuration of an alias whose aws
// block is set: resolveAWS's checks, then, when the block names
// shared_config_files or assume_role, the credentials this provider resolves
// itself, with the error on the attribute behind the failing stage.
// assumeRoleTimeout bounds the AssumeRole call.
func configureAWS(ctx context.Context, data AnthropicProviderModel, assumeRoleTimeout time.Duration) (*anthropicaws.ClientConfig, diag.Diagnostics) {
	cfg, source, diags := resolveAWS(ctx, data)
	if diags.HasError() || source == nil {
		return cfg, diags
	}
	if err := resolveAWSCredentials(ctx, cfg, *source, assumeRoleTimeout); err != nil {
		summary, attribute := awsCredentialErrorTarget(*source, err)
		diags.AddAttributeError(attribute, summary, err.Error())
	}
	return cfg, diags
}

// awsCredentialErrorTarget returns the summary and attribute of a
// resolveAWSCredentials error: the AssumeRole call goes to role_arn, the
// lifetime of the role's credentials to duration, and anything about the
// starting credentials to where they come from.
func awsCredentialErrorTarget(src awsSource, err error) (string, path.Path) {
	role := path.Root("aws").AtName("assume_role")
	if stageErr, ok := errors.AsType[*awsCredentialError](err); ok {
		switch stageErr.stage {
		case awsStageAssumeRole:
			return "Unable to Assume Role", role.AtName("role_arn")
		case awsStageRoleCredentials:
			return "Unable to Assume Role", role.AtName("duration")
		case awsStageStartingCredentials:
		}
	}
	return "Unable to Resolve AWS Credentials", src.credentialAttribute
}

// awsCredentialAttribute is the attribute the starting credentials come from:
// shared_config_files, profile, or else the block (access_key or the default
// chain).
func awsCredentialAttribute(m awsModel) path.Path {
	switch {
	case !m.SharedConfigFiles.IsNull():
		return path.Root("aws").AtName("shared_config_files")
	case m.Profile.ValueString() != "":
		return path.Root("aws").AtName("profile")
	default:
		return path.Root("aws")
	}
}

// resolveAWS checks the configuration of a provider alias whose aws block is
// set and returns the SDK's client configuration for it, and, when the block
// names shared_config_files or assume_role, how this provider resolves the
// credentials itself. data.WorkspaceID is known: Configure rejects an unknown
// one first.
func resolveAWS(ctx context.Context, data AnthropicProviderModel) (*anthropicaws.ClientConfig, *awsSource, diag.Diagnostics) {
	diags := checkAWSPlatformConflicts(data)
	if diags.HasError() {
		return nil, nil, diags
	}

	if data.AWS.IsUnknown() {
		diags.AddAttributeError(path.Root("aws"), "Unknown AWS Configuration",
			"The aws block depends on a value that is not known until apply. Provider configuration must be known at plan time.")
		return nil, nil, diags
	}
	var m awsModel
	diags.Append(data.AWS.As(ctx, &m, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil, nil, diags
	}

	diags.Append(checkAWSUnknown(m)...)
	diags.Append(checkBaseURL(path.Root("aws").AtName("base_url"), "aws.base_url", m.BaseURL.ValueString(), awsBaseURLEnv)...)
	if diags.HasError() {
		return nil, nil, diags
	}

	sources := checkAWSCredentialSources(m, &diags)
	configFiles := readSharedConfigFiles(ctx, m, &diags)
	role := resolveAWSRole(ctx, m, &diags)
	workspaceID := resolveAWSWorkspace(data, &diags)

	// ANTHROPIC_AWS_API_KEY fills api_key only when the block sets no
	// credential of its own: a configured argument wins over the environment.
	// Decided once and handed to the SDK as is, so that the region check
	// below and the SDK agree on whether requests are signed.
	apiKey := m.APIKey.ValueString()
	if sources == 0 && role == nil && len(configFiles) == 0 {
		apiKey = os.Getenv("ANTHROPIC_AWS_API_KEY")
	}
	region := checkAWSRegion(m, apiKey, &diags)
	if diags.HasError() {
		return nil, nil, diags
	}

	var source *awsSource
	if role != nil || len(configFiles) > 0 {
		source = &awsSource{region: region, configFiles: configFiles, role: role, credentialAttribute: awsCredentialAttribute(m)}
	}
	return &anthropicaws.ClientConfig{
		APIKey:             apiKey,
		AWSAccessKey:       m.AccessKey.ValueString(),
		AWSSecretAccessKey: m.SecretKey.ValueString(),
		AWSSessionToken:    m.SessionToken.ValueString(),
		AWSProfile:         m.Profile.ValueString(),
		AWSRegion:          m.Region.ValueString(),
		WorkspaceID:        workspaceID,
		BaseURL:            m.BaseURL.ValueString(),
	}, source, diags
}

// checkAWSPlatformConflicts reports every other credential configured beside
// the aws block. Configured values, not resolved ones: an Anthropic credential
// written in the configuration is a mistake to report, even when unknown at
// plan time, while the same credential exported in the environment is ignored
// (see ignoredFirstPartyEnvironment).
func checkAWSPlatformConflicts(data AnthropicProviderModel) diag.Diagnostics {
	var diags diag.Diagnostics
	for _, other := range []struct {
		name  string
		value attr.Value
	}{
		{"api_key", data.ApiKey},
		{"admin_api_key", data.AdminApiKey},
		{"auth_token", data.AuthToken},
		{"federation", data.Federation},
		{"api_federation", data.APIFederation},
		{"cli", data.CLI},
	} {
		if !other.value.IsNull() {
			diags.AddAttributeError(path.Root("aws"), "Conflicting Platform Configuration",
				fmt.Sprintf("aws and %s cannot both be set: the aws block reaches Claude Platform on AWS with AWS "+
					"credentials, where no Anthropic credential is accepted. Use a separate provider alias for each "+
					"organization.", other.name))
		}
	}
	return diags
}

// checkAWSUnknown reports an attribute unknown at plan time. Unknown is an
// error, not unset, as for the federation block: read as unset, an unknown
// region would sign for the AWS_REGION of the machine running the plan, and an
// unknown credential would fall back to the default chain, another identity.
func checkAWSUnknown(m awsModel) diag.Diagnostics {
	var diags diag.Diagnostics
	for _, a := range []struct {
		name    string
		unknown bool
	}{
		{"region", m.Region.IsUnknown()},
		{"profile", m.Profile.IsUnknown()},
		{"api_key", m.APIKey.IsUnknown()},
		{"access_key", m.AccessKey.IsUnknown()},
		{"secret_key", m.SecretKey.IsUnknown()},
		{"session_token", m.SessionToken.IsUnknown()},
		{"base_url", m.BaseURL.IsUnknown()},
		{"assume_role", m.AssumeRole.IsUnknown()},
		{"shared_config_files", m.SharedConfigFiles.IsUnknown()},
	} {
		if a.unknown {
			diags.AddAttributeError(path.Root("aws").AtName(a.name), "Unknown AWS Configuration",
				fmt.Sprintf("aws.%s depends on a value that is not known until apply. Provider configuration must be known at plan time.", a.name))
		}
	}
	return diags
}

// checkAWSCredentialSources states one credential source, since the SDK would
// otherwise pick by a precedence the configuration does not show, and returns
// how many the block sets.
func checkAWSCredentialSources(m awsModel, diags *diag.Diagnostics) int {
	sources := 0
	for _, set := range []bool{m.APIKey.ValueString() != "", m.AccessKey.ValueString() != "" || m.SecretKey.ValueString() != "", m.Profile.ValueString() != ""} {
		if set {
			sources++
		}
	}
	if sources > 1 {
		diags.AddAttributeError(path.Root("aws"), "Conflicting AWS Credentials",
			"Set at most one of aws.api_key, aws.access_key/aws.secret_key and aws.profile.")
	}
	if (m.AccessKey.ValueString() == "") != (m.SecretKey.ValueString() == "") {
		diags.AddAttributeError(path.Root("aws"), "Incomplete AWS Credentials",
			"aws.access_key and aws.secret_key must be set together.")
	}
	if m.SessionToken.ValueString() != "" && m.AccessKey.ValueString() == "" {
		diags.AddAttributeError(path.Root("aws").AtName("session_token"), "Incomplete AWS Credentials",
			"aws.session_token is only used with aws.access_key and aws.secret_key.")
	}
	return sources
}

// readSharedConfigFiles returns the paths of shared_config_files, a leading ~
// expanded, each checked to be a regular file this process can read: the AWS
// SDK skips a file it cannot open and falls back to other credentials. An
// empty list is refused for the same reason: read as unset, it would fall back
// to the ambient identity.
func readSharedConfigFiles(ctx context.Context, m awsModel, diags *diag.Diagnostics) []string {
	if m.SharedConfigFiles.IsNull() || m.SharedConfigFiles.IsUnknown() {
		return nil
	}
	attribute := path.Root("aws").AtName("shared_config_files")
	if len(m.SharedConfigFiles.Elements()) == 0 {
		diags.AddAttributeError(attribute, "Invalid AWS Configuration",
			"aws.shared_config_files must name at least one file. Remove the attribute to take the credentials from "+
				"profile, access_key or the AWS default chain.")
		return nil
	}
	var files []string
	diags.Append(m.SharedConfigFiles.ElementsAs(ctx, &files, false)...)
	for i, p := range files {
		if p == "" {
			diags.AddAttributeError(attribute, "Invalid AWS Configuration",
				"aws.shared_config_files must not contain an empty path.")
			continue
		}
		expanded, err := checkSharedConfigFile(p)
		if err != nil {
			diags.AddAttributeError(attribute, "Invalid AWS Configuration", fmt.Sprintf(
				"aws.shared_config_files: %s. Each path must name a file this process can read.", err))
			continue
		}
		files[i] = expanded
	}
	if len(files) > 0 && (m.APIKey.ValueString() != "" || m.AccessKey.ValueString() != "") {
		diags.AddAttributeError(path.Root("aws").AtName("shared_config_files"), "Conflicting AWS Credentials",
			"aws.shared_config_files names where credentials are read from and cannot be combined with aws.api_key or aws.access_key.")
	}
	return files
}

// checkSharedConfigFile expands a leading "~", "~/" or "~" and the
// platform's separator ("~\" on Windows) of p to the home directory, which the
// AWS SDK does not do, and returns the path once it names a regular file that
// opens.
func checkSharedConfigFile(p string) (string, error) {
	if p == "~" || strings.HasPrefix(p, "~/") || strings.HasPrefix(p, "~"+string(filepath.Separator)) {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("cannot expand %q: %w", p, err)
		}
		p = filepath.Join(home, p[1:])
	}
	info, err := os.Stat(p)
	if err != nil {
		return "", fmt.Errorf("cannot read %q: %w", p, err)
	}
	if !info.Mode().IsRegular() {
		return "", fmt.Errorf("%q is not a regular file", p)
	}
	f, err := os.Open(p) // #nosec G304 -- a path the configuration names, opened only to check it
	if err != nil {
		return "", fmt.Errorf("cannot read %q: %w", p, err)
	}
	_ = f.Close()
	return p, nil
}

// resolveAWSRole checks the assume_role object and returns the role to
// assume, or nil without it. A set object is a role, whatever its values: an
// empty role_arn is an error, never a fallback to the starting credentials.
func resolveAWSRole(ctx context.Context, m awsModel, diags *diag.Diagnostics) *awsRole {
	if m.AssumeRole.IsNull() || m.AssumeRole.IsUnknown() {
		return nil
	}
	var a awsAssumeRoleModel
	if d := m.AssumeRole.As(ctx, &a, basetypes.ObjectAsOptions{}); d.HasError() {
		diags.Append(d...)
		return nil
	}
	if !checkAssumeRoleKnown(a, diags) {
		return nil
	}
	attribute := path.Root("aws").AtName("assume_role")
	if m.APIKey.ValueString() != "" {
		diags.AddAttributeError(attribute, "Conflicting AWS Credentials",
			"aws.assume_role assumes a role with AWS credentials and cannot be combined with aws.api_key.")
	}
	role := &awsRole{
		arn:         a.RoleARN.ValueString(),
		sessionName: defaultRoleSessionName,
		externalID:  a.ExternalID.ValueString(),
		duration:    roleDuration(a.Duration, diags),
	}
	if !roleARNPattern.MatchString(role.arn) {
		diags.AddAttributeError(attribute.AtName("role_arn"), "Invalid Role ARN", fmt.Sprintf(
			"aws.assume_role.role_arn must be an IAM role ARN (arn:<partition>:iam::<account-id>:role/<name>), got %q.", role.arn))
	}
	if !a.SessionName.IsNull() {
		role.sessionName = a.SessionName.ValueString()
		if !roleSessionNamePattern.MatchString(role.sessionName) {
			diags.AddAttributeError(attribute.AtName("session_name"), "Invalid Role Session Name", fmt.Sprintf(
				"aws.assume_role.session_name must be 2 to 64 letters, digits or characters among +=,.@_-, got %q.", role.sessionName))
		}
	}
	return role
}

// checkAssumeRoleKnown reports each attribute of assume_role unknown at plan
// time, for the reason checkAWSUnknown gives, and says whether all are known.
func checkAssumeRoleKnown(a awsAssumeRoleModel, diags *diag.Diagnostics) bool {
	known := true
	for _, v := range []struct {
		name  string
		value attr.Value
	}{
		{"role_arn", a.RoleARN}, {"session_name", a.SessionName}, {"external_id", a.ExternalID}, {"duration", a.Duration},
	} {
		if v.value.IsUnknown() {
			known = false
			diags.AddAttributeError(path.Root("aws").AtName("assume_role").AtName(v.name), "Unknown AWS Configuration",
				fmt.Sprintf("aws.assume_role.%s depends on a value that is not known until apply. Provider configuration must be known at plan time.", v.name))
		}
	}
	return known
}

// roleDuration parses assume_role.duration, defaultRoleDuration when unset.
// time.ParseDuration refuses a value that overflows a time.Duration, so the
// range check sees the real value.
func roleDuration(v types.String, diags *diag.Diagnostics) time.Duration {
	if v.IsNull() {
		return defaultRoleDuration
	}
	d, err := time.ParseDuration(v.ValueString())
	if err != nil || d < minRoleDuration || d > maxRoleDuration {
		diags.AddAttributeError(path.Root("aws").AtName("assume_role").AtName("duration"), "Invalid Role Duration", fmt.Sprintf(
			"aws.assume_role.duration must be a duration from 15m to 12h, such as \"1h\" or \"45m\", got %q.", v.ValueString()))
		return defaultRoleDuration
	}
	return d
}

// resolveAWSWorkspace returns the workspace the gateway needs as a header on
// every inference and resource request. The SDK refuses to build a client
// without it, even for an alias that only manages workspaces.
func resolveAWSWorkspace(data AnthropicProviderModel, diags *diag.Diagnostics) string {
	workspaceID := data.WorkspaceID.ValueString()
	if workspaceID == "" {
		workspaceID = os.Getenv(awsWorkspaceIDEnv)
		// The attribute's shape is checked at plan time, the variable's here:
		// a stray newline or a wrong value would otherwise reach the header,
		// where net/http rejects every request with an error naming nothing.
		if workspaceID != "" && !workspaceIDPattern.MatchString(workspaceID) {
			diags.AddAttributeError(path.Root("workspace_id"), "Invalid Workspace",
				fmt.Sprintf("The %s environment variable must be a workspace ID (wrkspc_ followed by letters and "+
					"digits), got %q.", awsWorkspaceIDEnv, workspaceID))
		}
	}
	if workspaceID == "" {
		diags.AddAttributeError(path.Root("workspace_id"), "Missing Workspace",
			"Claude Platform on AWS identifies the workspace of every inference and resource request by the "+
				"anthropic-workspace-id header. Set workspace_id or the "+awsWorkspaceIDEnv+" environment variable "+
				"(ANTHROPIC_WORKSPACE_ID is not read with the aws block). A configuration that only manages workspaces "+
				"needs one too: any workspace of the same region.")
	}
	return workspaceID
}

// checkAWSRegion returns the region the SDK will use. The SDK falls back to
// these variables itself; checking them here puts the error on the attribute
// instead of in an SDK message.
func checkAWSRegion(m awsModel, apiKey string, diags *diag.Diagnostics) string {
	region := firstNonEmpty(m.Region.ValueString(), os.Getenv("AWS_REGION"), os.Getenv("AWS_DEFAULT_REGION"))
	signs := apiKey == ""
	derivesURL := firstNonEmpty(m.BaseURL.ValueString(), os.Getenv(awsBaseURLEnv)) == ""
	if region == "" && (signs || derivesURL) {
		diags.AddAttributeError(path.Root("aws").AtName("region"), "Missing AWS Region",
			"Set aws.region or the AWS_REGION environment variable: it selects the gateway endpoint and the SigV4 "+
				"signing region, and a workspace is reachable only through the region it was created in.")
	}
	return region
}

// resolveAWSCredentials replaces the credentials of cfg with static ones that
// this provider resolves itself, when the block names shared_config_files or
// assume_role: from the files, a profile, access_key/secret_key or the AWS
// default chain, then, with assume_role, from the role assumed with them
// within assumeRoleTimeout, as the AWS provider's assume_role does. The SDK
// client takes static credentials and does not refresh them, so credentials
// about to expire are refused. AWS refuses an assume_role.duration over an
// hour for a role assumed from another role's credentials. The STS endpoint
// follows the SDK's own AWS_ENDPOINT_URL_STS. An error is an
// *awsCredentialError naming the stage that failed.
func resolveAWSCredentials(ctx context.Context, cfg *anthropicaws.ClientConfig, src awsSource, assumeRoleTimeout time.Duration) error {
	base, err := awsconfig.LoadDefaultConfig(ctx, awsLoadOptions(cfg, src)...)
	if err != nil {
		return &awsCredentialError{awsStageStartingCredentials, fmt.Errorf("load the AWS configuration: %w", ambientProfileHint(err, cfg, src))}
	}
	// Not bounded: credential_process or an SSO login may wait on a person.
	// base.Credentials caches them, so AssumeRole below signs without
	// resolving them again under its own deadline.
	creds, err := base.Credentials.Retrieve(ctx)
	if err != nil {
		return &awsCredentialError{awsStageStartingCredentials, fmt.Errorf("retrieve the AWS credentials: %w", err)}
	}
	stage, hint := awsStageStartingCredentials, "refresh the login, or raise duration_seconds of the profile's role"
	if src.role != nil {
		starting := creds
		if creds, err = assumeAWSRole(ctx, base, *src.role, assumeRoleTimeout); err != nil {
			return &awsCredentialError{awsStageAssumeRole, chainedDurationHint(err, starting, *src.role)}
		}
		stage, hint = awsStageRoleCredentials, "raise aws.assume_role.duration"
	}
	if err := checkCredentialLifetime(creds, time.Now(), hint); err != nil {
		return &awsCredentialError{stage, err}
	}
	cfg.AWSProfile = ""
	cfg.AWSAccessKey = creds.AccessKeyID
	cfg.AWSSecretAccessKey = creds.SecretAccessKey
	cfg.AWSSessionToken = creds.SessionToken
	return nil
}

// ambientProfileHint names AWS_PROFILE in a missing-profile error the block
// did not ask for: the AWS SDK requires the profile of that variable to exist
// even when the starting credentials are access_key and secret_key, and its
// own message names neither.
func ambientProfileHint(err error, cfg *anthropicaws.ClientConfig, src awsSource) error {
	if _, ok := errors.AsType[awsconfig.SharedConfigProfileNotExistError](err); !ok ||
		cfg.AWSProfile != "" || len(src.configFiles) > 0 || os.Getenv("AWS_PROFILE") == "" {
		return err
	}
	return fmt.Errorf("%w. The AWS_PROFILE environment variable names that profile, and the AWS SDK requires it to "+
		"exist even when the block sets access_key: define the profile, or unset AWS_PROFILE for this run", err)
}

// chainedDurationHint explains an AssumeRole failure that role chaining may
// cause: AWS refuses a duration over maxChainedRoleDuration when the starting
// credentials are a role's, which temporary ones (a session token) may be.
// AWS's message names the duration but not the reason.
func chainedDurationHint(err error, starting awssdk.Credentials, role awsRole) error {
	if starting.SessionToken == "" || role.duration <= maxChainedRoleDuration {
		return err
	}
	return fmt.Errorf("%w. The starting credentials are temporary: if they are a role's (role chaining), AWS "+
		"refuses a duration over 1h, so lower aws.assume_role.duration", err)
}

// awsLoadOptions returns the AWS SDK options of resolveAWSCredentials. With
// shared_config_files, the named files are the only shared configuration: a
// profile set here (default unless profile says otherwise) wins over
// AWS_PROFILE and over the environment's keys and web identity, which the SDK
// otherwise ranks before an implicit default profile, and an empty, non-nil
// credentials file list keeps AWS_SHARED_CREDENTIALS_FILE and
// ~/.aws/credentials from being merged over the files.
func awsLoadOptions(cfg *anthropicaws.ClientConfig, src awsSource) []func(*awsconfig.LoadOptions) error {
	opts := []func(*awsconfig.LoadOptions) error{awsconfig.WithRegion(src.region)}
	profile := cfg.AWSProfile
	if len(src.configFiles) > 0 {
		if profile == "" {
			profile = "default"
		}
		opts = append(opts, awsconfig.WithSharedConfigFiles(src.configFiles), awsconfig.WithSharedCredentialsFiles([]string{}))
	}
	if profile != "" {
		opts = append(opts, awsconfig.WithSharedConfigProfile(profile))
	}
	if cfg.AWSAccessKey != "" {
		opts = append(opts, awsconfig.WithCredentialsProvider(
			credentials.NewStaticCredentialsProvider(cfg.AWSAccessKey, cfg.AWSSecretAccessKey, cfg.AWSSessionToken)))
	}
	return opts
}

// assumeAWSRole assumes role with the credentials of base, within timeout: an
// STS endpoint that does not answer would otherwise hold Configure until
// Terraform gives up.
func assumeAWSRole(ctx context.Context, base awssdk.Config, role awsRole, timeout time.Duration) (awssdk.Credentials, error) {
	provider := stscreds.NewAssumeRoleProvider(sts.NewFromConfig(base), role.arn, func(o *stscreds.AssumeRoleOptions) {
		o.RoleSessionName = role.sessionName
		o.Duration = role.duration
		if role.externalID != "" {
			o.ExternalID = awssdk.String(role.externalID)
		}
	})
	stsCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	creds, err := provider.Retrieve(stsCtx)
	if err != nil && stsCtx.Err() != nil && ctx.Err() == nil {
		return creds, fmt.Errorf("assume %s: timed out after %s waiting for STS: %w", role.arn, timeout, err)
	}
	if err != nil {
		return creds, fmt.Errorf("assume %s: %w", role.arn, err)
	}
	return creds, nil
}

// checkCredentialLifetime refuses credentials with less than
// minCredentialLifetime left at now: handed to the SDK client as static ones,
// they are never refreshed and must outlast the run. hint says what to change.
func checkCredentialLifetime(creds awssdk.Credentials, now time.Time, hint string) error {
	if !creds.CanExpire || !creds.Expires.Before(now.Add(minCredentialLifetime)) {
		return nil
	}
	return fmt.Errorf("the AWS credentials expire at %s, in less than 5 minutes, and are not refreshed during the run: %s",
		creds.Expires.UTC().Format(time.RFC3339), hint)
}

// newAWSClient builds the single SDK client of a Claude Platform on AWS alias.
// Credentials are resolved now (shared files, SSO, STS or IMDS for the default
// chain), so a missing identity fails at Configure rather than mid-apply.
//
// aws.NewClient returns options, not a client: they become one through
// anthropic.NewClient, and the marker option is what keeps the first-party
// environment out of it. Without it, DefaultClientOptions would add the
// x-api-key of an exported ANTHROPIC_API_KEY to every signed request, and
// ANTHROPIC_BASE_URL (or an ant profile's base URL) would replace the gateway.
// ANTHROPIC_BASE_URL is deliberately not re-applied as newSDKClient does for
// first party; the SDK's own ANTHROPIC_AWS_BASE_URL still is.
//
// extra are request options for tests (an HTTP client); they go before the
// SDK's SigV4 middleware, which signs whatever they change.
func newAWSClient(ctx context.Context, cfg anthropicaws.ClientConfig, extra ...option.RequestOption) (*anthropic.Client, error) {
	baseURL, credentials := platform.BaseURLWithoutUserInfo(cfg.BaseURL, awsBaseURLEnv, true)
	cfg.BaseURL = baseURL
	opts := append([]option.RequestOption{option.WithMiddleware(platform.NotFoundGuard(platform.AWS))}, credentials...)
	opts = append(opts, extra...)
	awsClient, err := anthropicaws.NewClient(ctx, cfg, opts...)
	if err != nil {
		return nil, err
	}
	client := anthropic.NewClient(append([]option.RequestOption{option.WithoutEnvironmentDefaults()}, awsClient.Options...)...)
	return &client, nil
}

// ignoredFirstPartyEnvironment logs the first-party variables a platform alias
// does not read. A debug line, not a warning: a CI job that manages both a
// first-party and a platform organization exports them for the first-party
// alias, and the SDKs' platform clients ignore them the same way.
func ignoredFirstPartyEnvironment(ctx context.Context, p platform.Platform) {
	for _, name := range []string{
		"ANTHROPIC_API_KEY", "ANTHROPIC_ADMIN_API_KEY", "ANTHROPIC_AUTH_TOKEN",
		"ANTHROPIC_BASE_URL", "ANTHROPIC_WORKSPACE_ID",
	} {
		if os.Getenv(name) != "" {
			tflog.Debug(ctx, "environment variable ignored by a platform provider configuration",
				map[string]any{"variable": name, "platform": string(p)})
		}
	}
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}
