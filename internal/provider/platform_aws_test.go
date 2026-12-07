// Copyright (c) Ippon
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/anthropics/anthropic-sdk-go"
	anthropicaws "github.com/anthropics/anthropic-sdk-go/aws"
	"github.com/anthropics/anthropic-sdk-go/option"
	awssdk "github.com/aws/aws-sdk-go-v2/aws"
	v4 "github.com/aws/aws-sdk-go-v2/aws/signer/v4"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	"github.com/ippontech/terraform-provider-anthropic/internal/admin"
	"github.com/ippontech/terraform-provider-anthropic/internal/platform"
	"github.com/ippontech/terraform-provider-anthropic/internal/services/workspaces"
)

const (
	awsService       = "aws-external-anthropic"
	awsTestRegion    = "us-west-2"
	awsTestWorkspace = "wrkspc_01AwsTestWorkspace"
	// AWS's documented example credentials: never valid anywhere.
	awsTestAccessKey = "AKIAIOSFODNN7EXAMPLE"
	awsTestSecretKey = "wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY"
	awsTestRoleARN   = "arn:aws:iam::123456789012:role/test-role"
)

// isolateAWSEnv removes every variable the AWS SDK's credential chain or the
// Anthropic SDK's AWS client reads, and points the shared configuration files
// at empty ones, so a test sees no ambient AWS identity: no ~/.aws, no exported
// key, no instance metadata service.
func isolateAWSEnv(t *testing.T) {
	t.Helper()
	clearCredentialEnv(t)
	for _, k := range []string{
		"AWS_ACCESS_KEY_ID", "AWS_SECRET_ACCESS_KEY", "AWS_SESSION_TOKEN", "AWS_SECURITY_TOKEN",
		"AWS_PROFILE", "AWS_DEFAULT_PROFILE", "AWS_REGION", "AWS_DEFAULT_REGION", "AWS_CA_BUNDLE",
		"AWS_WEB_IDENTITY_TOKEN_FILE", "AWS_ROLE_ARN", "AWS_ROLE_SESSION_NAME",
		"AWS_CONTAINER_CREDENTIALS_RELATIVE_URI", "AWS_CONTAINER_CREDENTIALS_FULL_URI",
		"AWS_CONTAINER_AUTHORIZATION_TOKEN",
		"ANTHROPIC_AWS_API_KEY", "ANTHROPIC_AWS_WORKSPACE_ID", "ANTHROPIC_AWS_BASE_URL",
	} {
		t.Setenv(k, "")
		if err := os.Unsetenv(k); err != nil {
			t.Fatalf("unset %s: %v", k, err)
		}
	}
	dir := t.TempDir()
	for k, name := range map[string]string{"AWS_CONFIG_FILE": "config", "AWS_SHARED_CREDENTIALS_FILE": "credentials"} {
		f := filepath.Join(dir, name)
		if err := os.WriteFile(f, nil, 0o600); err != nil {
			t.Fatal(err)
		}
		t.Setenv(k, f)
	}
	t.Setenv("AWS_EC2_METADATA_DISABLED", "true")
	// No test reaches the real STS: one that assumes a role sets its own
	// fake endpoint after this.
	sts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("request sent to the default STS endpoint: %s %s", r.Method, r.URL)
		w.WriteHeader(http.StatusTeapot)
	}))
	t.Cleanup(sts.Close)
	t.Setenv("AWS_ENDPOINT_URL_STS", sts.URL)
}

var assumeRoleAttrTypes = map[string]tftypes.Type{
	"role_arn": tftypes.String, "session_name": tftypes.String, "external_id": tftypes.String, "duration": tftypes.String,
}

var awsAttrTypes = map[string]tftypes.Type{
	"region": tftypes.String, "profile": tftypes.String, "api_key": tftypes.String,
	"access_key": tftypes.String, "secret_key": tftypes.String, "session_token": tftypes.String,
	"base_url": tftypes.String, "assume_role": tftypes.Object{AttributeTypes: assumeRoleAttrTypes},
	"shared_config_files": tftypes.List{ElementType: tftypes.String},
}

// assumeRole is an assume_role object holding attrs, every other attribute
// null, or an unknown object when attrs is tftypes.UnknownValue.
func assumeRole(attrs any) tftypes.Value {
	typ := tftypes.Object{AttributeTypes: assumeRoleAttrTypes}
	set, ok := attrs.(map[string]any)
	if !ok {
		return tftypes.NewValue(typ, attrs)
	}
	values := map[string]tftypes.Value{}
	for name, t := range assumeRoleAttrTypes {
		values[name] = tftypes.NewValue(t, nil)
	}
	for name, v := range set {
		values[name] = tftypes.NewValue(assumeRoleAttrTypes[name], v)
	}
	return tftypes.NewValue(typ, values)
}

// role is an assume_role object for awsTestRoleARN.
func role() tftypes.Value { return assumeRole(map[string]any{"role_arn": awsTestRoleARN}) }

// awsValue is an aws block holding attrs, every other attribute null.
func awsValue(attrs map[string]any) tftypes.Value {
	values := map[string]tftypes.Value{}
	for name, typ := range awsAttrTypes {
		values[name] = tftypes.NewValue(typ, nil)
	}
	for name, v := range attrs {
		if value, ok := v.(tftypes.Value); ok {
			values[name] = value
			continue
		}
		values[name] = tftypes.NewValue(awsAttrTypes[name], v)
	}
	return tftypes.NewValue(tftypes.Object{AttributeTypes: awsAttrTypes}, values)
}

func tfString(v string) tftypes.Value { return tftypes.NewValue(tftypes.String, v) }

// recordedRequest is one request the fake gateway received.
type recordedRequest struct {
	method, path, rawPath string
	header                http.Header
	body                  []byte
	// sigErr is nil when the SigV4 signature recomputed from the request
	// matches the one it carries.
	sigErr error
}

// sigv4Gateway is a fake Claude Platform on AWS gateway. It recomputes each
// request's SigV4 signature with the AWS SDK's own signer, the expected
// credentials and the X-Amz-Date the request carries, over exactly the headers
// the request says it signed, and records whether the two match. respond
// answers the n-th request (from 1).
type sigv4Gateway struct {
	srv     *httptest.Server
	creds   awssdk.Credentials
	region  string
	respond func(w http.ResponseWriter, r *http.Request, n int)

	mu       sync.Mutex
	requests []recordedRequest
}

func newSigV4Gateway(t *testing.T, creds awssdk.Credentials, respond func(http.ResponseWriter, *http.Request, int)) *sigv4Gateway {
	t.Helper()
	g := &sigv4Gateway{creds: creds, region: awsTestRegion, respond: respond}
	g.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		g.mu.Lock()
		g.requests = append(g.requests, recordedRequest{
			method: r.Method, path: r.URL.Path, rawPath: r.URL.EscapedPath(),
			header: r.Header.Clone(), body: body, sigErr: verifySigV4(r, body, g.creds, g.region),
		})
		n := len(g.requests)
		g.mu.Unlock()
		g.respond(w, r, n)
	}))
	t.Cleanup(g.srv.Close)
	return g
}

func (g *sigv4Gateway) recorded() []recordedRequest {
	g.mu.Lock()
	defer g.mu.Unlock()
	return append([]recordedRequest(nil), g.requests...)
}

var sigV4Header = regexp.MustCompile(`^AWS4-HMAC-SHA256 Credential=([^,]+), SignedHeaders=([^,]+), Signature=([0-9a-f]{64})$`)

func verifySigV4(r *http.Request, body []byte, creds awssdk.Credentials, region string) error {
	auth := r.Header.Get("Authorization")
	m := sigV4Header.FindStringSubmatch(auth)
	if m == nil {
		return fmt.Errorf("authorization %q is not a SigV4 signature", auth)
	}
	signingTime, err := time.Parse("20060102T150405Z", r.Header.Get("X-Amz-Date"))
	if err != nil {
		return fmt.Errorf("x-amz-date: %w", err)
	}

	// The request as the client signed it: same method, host, escaped path,
	// query, signed headers and body length.
	replay, err := http.NewRequest(r.Method, "http://"+r.Host+r.URL.RequestURI(), bytes.NewReader(body))
	if err != nil {
		return err
	}
	for _, name := range strings.Split(m[2], ";") {
		if name != "host" {
			replay.Header[http.CanonicalHeaderKey(name)] = r.Header.Values(name)
		}
	}
	sum := sha256.Sum256(body)
	if err := v4.NewSigner().SignHTTP(context.Background(), creds, replay, hex.EncodeToString(sum[:]), awsService, region, signingTime); err != nil {
		return err
	}
	if got := replay.Header.Get("Authorization"); got != auth {
		return fmt.Errorf("signature mismatch:\n got  %s\n want %s", auth, got)
	}
	return nil
}

func jsonResponse(w http.ResponseWriter, status int, body string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write([]byte(body))
}

// gatewayAnswers answers like the API for the routes the tests call, with a
// 429 on the first attempt of a route whose path ends in "/rate-limited".
func gatewayAnswers(w http.ResponseWriter, r *http.Request, _ int) {
	switch {
	case strings.HasSuffix(r.URL.Path, "/v1/files"):
		jsonResponse(w, 200, `{"id":"file_1","type":"file","filename":"a.txt","mime_type":"text/plain","size_bytes":5,"created_at":"2026-10-25T00:00:00Z"}`)
	case strings.HasSuffix(r.URL.Path, "/count_tokens"):
		jsonResponse(w, 200, `{"input_tokens":3}`)
	default:
		jsonResponse(w, 200, `{"id":"x","type":"model"}`)
	}
}

// trapServer fails the test if anything reaches it: it stands for
// ANTHROPIC_BASE_URL, which a platform alias must not read.
func trapServer(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("request sent to ANTHROPIC_BASE_URL: %s %s", r.Method, r.URL)
		w.WriteHeader(http.StatusTeapot)
	}))
	t.Cleanup(srv.Close)
	return srv
}

// exportFirstPartyEnvironment exports every first-party variable a platform
// alias must ignore.
func exportFirstPartyEnvironment(t *testing.T) {
	t.Helper()
	t.Setenv("ANTHROPIC_API_KEY", "sk-ant-api03-first-party")
	t.Setenv("ANTHROPIC_ADMIN_API_KEY", "sk-ant-admin01-first-party")
	t.Setenv("ANTHROPIC_AUTH_TOKEN", "sk-ant-oat01-first-party")
	t.Setenv("ANTHROPIC_WORKSPACE_ID", "wrkspc_first_party")
	t.Setenv("ANTHROPIC_BASE_URL", trapServer(t).URL)
}

// TestConfigureAWSSignsEveryRequest is the SigV4 test of the aws block, with
// static credentials, with and without a session token. Every first-party
// variable is exported and must have no effect. It covers a JSON GET and
// POST, a multipart upload, an Admin API path holding an encoded KMS ARN, and
// a request replayed after a 429 (signed again, with its new retry count).
// Limit: it proves the signature is the AWS SDK signer's; whether the real
// gateway canonicalizes the requests the same way is not verified.
func TestConfigureAWSSignsEveryRequest(t *testing.T) {
	for _, sessionToken := range []string{"", "fake-session-token"} {
		t.Run(fmt.Sprintf("session token %t", sessionToken != ""), func(t *testing.T) {
			isolateAWSEnv(t)
			exportFirstPartyEnvironment(t)

			creds := awssdk.Credentials{AccessKeyID: awsTestAccessKey, SecretAccessKey: awsTestSecretKey, SessionToken: sessionToken}
			attempts := map[string]int{}
			var mu sync.Mutex
			gw := newSigV4Gateway(t, creds, func(w http.ResponseWriter, r *http.Request, n int) {
				mu.Lock()
				attempts[r.URL.Path]++
				first := attempts[r.URL.Path] == 1
				mu.Unlock()
				if first && strings.Contains(r.URL.Path, "workspaces") || first && strings.HasSuffix(r.URL.Path, "/count_tokens") {
					w.Header().Set("retry-after-ms", "1")
					jsonResponse(w, http.StatusTooManyRequests, `{"type":"error","error":{"type":"rate_limit_error","message":"slow down"}}`)
					return
				}
				gatewayAnswers(w, r, n)
			})

			block := map[string]any{"region": awsTestRegion, "access_key": awsTestAccessKey, "secret_key": awsTestSecretKey, "base_url": gw.srv.URL}
			if sessionToken != "" {
				block["session_token"] = sessionToken
			}
			p := &AnthropicProvider{version: "test"}
			pd := providerDataFrom(t, configureProviderInstance(t, p, map[string]tftypes.Value{
				"workspace_id": tfString(awsTestWorkspace),
				"aws":          awsValue(block),
			}))
			if pd.Platform != platform.AWS || pd.OAuthClient != nil || pd.AdminClient == nil || p.configuredPlatform() != platform.AWS {
				t.Fatalf("ProviderData = %+v, configured platform %q", pd, p.configuredPlatform())
			}

			ctx := context.Background()
			if _, err := pd.Client.Models.Get(ctx, "claude-sonnet-5-5", anthropic.ModelGetParams{}); err != nil {
				t.Fatalf("GET model: %v", err)
			}
			if _, err := pd.Client.Messages.CountTokens(ctx, anthropic.MessageCountTokensParams{
				Model:    "claude-sonnet-5-5",
				Messages: []anthropic.MessageParam{anthropic.NewUserMessage(anthropic.NewTextBlock("Hello"))},
			}); err != nil {
				t.Fatalf("POST count_tokens: %v", err)
			}
			if _, err := pd.Client.Files.Upload(ctx, anthropic.FileUploadParams{
				File: anthropic.File(strings.NewReader("hello"), "a.txt", "text/plain"),
			}); err != nil {
				t.Fatalf("multipart upload: %v", err)
			}
			arn := "arn:aws:kms:us-west-2:111122223333:key/1234abcd-12ab-34cd-56ef-1234567890ab"
			if _, err := pd.AdminClient.DoRequest(ctx, "GET", "/v1/organizations/external_keys/"+url.PathEscape(arn), nil); err != nil {
				t.Fatalf("GET external key: %v", err)
			}
			if _, err := pd.AdminClient.DoRequest(ctx, "POST", "/v1/organizations/workspaces", map[string]string{"name": "w"}); err != nil {
				t.Fatalf("POST workspace: %v", err)
			}

			reqs := gw.recorded()
			if len(reqs) != 7 {
				t.Fatalf("gateway received %d requests, want 7 (count_tokens and the workspace POST replayed once after a 429)", len(reqs))
			}
			retryCounts := map[string][]string{}
			for _, r := range reqs {
				label := r.method + " " + r.path
				if r.sigErr != nil {
					t.Errorf("%s: %v", label, r.sigErr)
				}
				scope := fmt.Sprintf("Credential=%s/%s/%s/%s/aws4_request", awsTestAccessKey, r.header.Get("X-Amz-Date")[:8], awsTestRegion, awsService)
				if !strings.Contains(r.header.Get("Authorization"), scope) {
					t.Errorf("%s: authorization %q lacks %q", label, r.header.Get("Authorization"), scope)
				}
				if got := r.header.Get("X-Amz-Security-Token"); got != sessionToken {
					t.Errorf("%s: x-amz-security-token = %q, want %q", label, got, sessionToken)
				}
				if v := r.header.Get("X-Api-Key"); v != "" {
					t.Errorf("%s: x-api-key sent: %q", label, v)
				}
				wantWorkspace := awsTestWorkspace
				if strings.HasPrefix(r.path, "/v1/organizations/") {
					wantWorkspace = ""
				}
				if got := r.header.Get("Anthropic-Workspace-Id"); got != wantWorkspace {
					t.Errorf("%s: anthropic-workspace-id = %q, want %q", label, got, wantWorkspace)
				}
				retryCounts[label] = append(retryCounts[label], r.header.Get("X-Stainless-Retry-Count"))
			}

			if got := retryCounts["POST /v1/messages/count_tokens"]; strings.Join(got, ",") != "0,1" {
				t.Errorf("count_tokens retry counts = %v, want [0 1]: the replay must be signed anew", got)
			}
			if got := retryCounts["POST /v1/organizations/workspaces"]; len(got) != 2 {
				t.Errorf("workspace POST sent %d times, want 2 (replayed on 429)", len(got))
			}
			upload := reqs[3]
			if !strings.HasPrefix(upload.header.Get("Content-Type"), "multipart/form-data") || !bytes.Contains(upload.body, []byte("hello")) {
				t.Errorf("upload: content-type %q, body %q", upload.header.Get("Content-Type"), upload.body)
			}
			if want := "/v1/organizations/external_keys/" + url.PathEscape(arn); reqs[4].rawPath != want {
				t.Errorf("external key path = %q, want %q", reqs[4].rawPath, want)
			}
		})
	}
}

// TestConfigureAWSCredentialSources: the other ways to authenticate. An AWS
// Console key goes out as x-api-key (SDK v1.84; the current platform page
// documents Authorization: Bearer, not verified against the gateway), never
// signed. A named profile and the default chain read credentials from
// temporary files and variables only.
func TestConfigureAWSCredentialSources(t *testing.T) {
	tests := []struct {
		name    string
		block   map[string]any
		setup   func(t *testing.T)
		wantKey string // x-api-key; empty means a SigV4 signature by profileCreds
	}{
		{
			name:    "api_key",
			block:   map[string]any{"region": awsTestRegion, "api_key": "aws-console-key"},
			wantKey: "aws-console-key",
		},
		{
			name:    "ANTHROPIC_AWS_API_KEY",
			block:   map[string]any{"region": awsTestRegion},
			setup:   func(t *testing.T) { t.Setenv("ANTHROPIC_AWS_API_KEY", "aws-console-key-env") },
			wantKey: "aws-console-key-env",
		},
		{
			name:  "profile",
			block: map[string]any{"region": awsTestRegion, "profile": "platform-admin"},
			setup: func(t *testing.T) {
				writeFile(t, os.Getenv("AWS_SHARED_CREDENTIALS_FILE"), fmt.Sprintf(
					"[default]\naws_access_key_id = AKIADEFAULTWRONG\naws_secret_access_key = wrong\n\n"+
						"[platform-admin]\naws_access_key_id = %s\naws_secret_access_key = %s\n", awsTestAccessKey, awsTestSecretKey))
			},
		},
		{
			// A configured credential wins over the environment: the exported
			// key, meant for another tool, is not sent.
			name:  "profile over ANTHROPIC_AWS_API_KEY",
			block: map[string]any{"region": awsTestRegion, "profile": "platform-admin"},
			setup: func(t *testing.T) {
				t.Setenv("ANTHROPIC_AWS_API_KEY", "aws-console-key-env")
				writeFile(t, os.Getenv("AWS_SHARED_CREDENTIALS_FILE"), fmt.Sprintf(
					"[platform-admin]\naws_access_key_id = %s\naws_secret_access_key = %s\n", awsTestAccessKey, awsTestSecretKey))
			},
		},
		{
			name:  "access_key over ANTHROPIC_AWS_API_KEY",
			block: map[string]any{"region": awsTestRegion, "access_key": awsTestAccessKey, "secret_key": awsTestSecretKey},
			setup: func(t *testing.T) { t.Setenv("ANTHROPIC_AWS_API_KEY", "aws-console-key-env") },
		},
		{
			// With no credential in the block, the exported key is used
			// before the default chain, as the SDK ranks them.
			name:  "ANTHROPIC_AWS_API_KEY over the default chain",
			block: map[string]any{},
			setup: func(t *testing.T) {
				t.Setenv("AWS_REGION", awsTestRegion)
				t.Setenv("AWS_ACCESS_KEY_ID", awsTestAccessKey)
				t.Setenv("AWS_SECRET_ACCESS_KEY", awsTestSecretKey)
				t.Setenv("ANTHROPIC_AWS_API_KEY", "aws-console-key-env")
			},
			wantKey: "aws-console-key-env",
		},
		{
			name:  "default chain",
			block: map[string]any{},
			setup: func(t *testing.T) {
				t.Setenv("AWS_REGION", awsTestRegion)
				t.Setenv("AWS_ACCESS_KEY_ID", awsTestAccessKey)
				t.Setenv("AWS_SECRET_ACCESS_KEY", awsTestSecretKey)
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			isolateAWSEnv(t)
			exportFirstPartyEnvironment(t)
			if tt.setup != nil {
				tt.setup(t)
			}
			gw := newSigV4Gateway(t, awssdk.Credentials{AccessKeyID: awsTestAccessKey, SecretAccessKey: awsTestSecretKey}, gatewayAnswers)
			tt.block["base_url"] = gw.srv.URL

			pd := providerDataFrom(t, configureProvider(t, map[string]tftypes.Value{
				"workspace_id": tfString(awsTestWorkspace),
				"aws":          awsValue(tt.block),
			}))
			if _, err := pd.Client.Models.Get(context.Background(), "claude-sonnet-5-5", anthropic.ModelGetParams{}); err != nil {
				t.Fatalf("request: %v", err)
			}

			r := gw.recorded()[0]
			if got := r.header.Get("X-Api-Key"); got != tt.wantKey {
				t.Errorf("x-api-key = %q, want %q", got, tt.wantKey)
			}
			if tt.wantKey != "" {
				if r.header.Get("Authorization") != "" || r.header.Get("X-Amz-Date") != "" {
					t.Errorf("a key request was also signed: %q", r.header.Get("Authorization"))
				}
			} else if r.sigErr != nil {
				t.Errorf("signature: %v", r.sigErr)
			}
			if got := r.header.Get("Anthropic-Workspace-Id"); got != awsTestWorkspace {
				t.Errorf("anthropic-workspace-id = %q", got)
			}
		})
	}
}

func writeFile(t *testing.T, name, contents string) {
	t.Helper()
	if err := os.WriteFile(name, []byte(contents), 0o600); err != nil {
		t.Fatal(err)
	}
}

// TestConfigureAWSEnvironmentFillsTheBlock: with an empty block, the
// workspace, region and base URL come from the platform's own variables,
// never from ANTHROPIC_WORKSPACE_ID or ANTHROPIC_BASE_URL.
func TestConfigureAWSEnvironmentFillsTheBlock(t *testing.T) {
	isolateAWSEnv(t)
	exportFirstPartyEnvironment(t)
	gw := newSigV4Gateway(t, awssdk.Credentials{AccessKeyID: awsTestAccessKey, SecretAccessKey: awsTestSecretKey}, gatewayAnswers)
	t.Setenv("AWS_REGION", awsTestRegion)
	t.Setenv("AWS_ACCESS_KEY_ID", awsTestAccessKey)
	t.Setenv("AWS_SECRET_ACCESS_KEY", awsTestSecretKey)
	t.Setenv("ANTHROPIC_AWS_WORKSPACE_ID", "wrkspc_01FromAwsEnv")
	t.Setenv("ANTHROPIC_AWS_BASE_URL", gw.srv.URL)

	pd := providerDataFrom(t, configureProvider(t, map[string]tftypes.Value{"aws": awsValue(nil)}))
	if _, err := pd.Client.Models.Get(context.Background(), "claude-sonnet-5-5", anthropic.ModelGetParams{}); err != nil {
		t.Fatalf("request: %v", err)
	}
	r := gw.recorded()[0]
	if r.sigErr != nil {
		t.Error(r.sigErr)
	}
	if got := r.header.Get("Anthropic-Workspace-Id"); got != "wrkspc_01FromAwsEnv" {
		t.Errorf("anthropic-workspace-id = %q, want the ANTHROPIC_AWS_WORKSPACE_ID value", got)
	}
}

// TestConfigureAWSEnvironmentAloneDoesNothing: the platform variables fill the
// block but never select the platform.
func TestConfigureAWSEnvironmentAloneDoesNothing(t *testing.T) {
	isolateAWSEnv(t)
	t.Setenv("AWS_REGION", awsTestRegion)
	t.Setenv("AWS_ACCESS_KEY_ID", awsTestAccessKey)
	t.Setenv("AWS_SECRET_ACCESS_KEY", awsTestSecretKey)
	t.Setenv("ANTHROPIC_AWS_WORKSPACE_ID", awsTestWorkspace)
	t.Setenv("ANTHROPIC_AWS_API_KEY", "aws-console-key")

	resp := configureProvider(t, nil)
	if !resp.Diagnostics.HasError() || resp.Diagnostics.Errors()[0].Summary() != "Missing Credentials" {
		t.Fatalf("diagnostics = %v, want the first-party Missing Credentials error", resp.Diagnostics)
	}

	var got http.Header
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r.Header.Clone()
		jsonResponse(w, 200, `{}`)
	}))
	defer srv.Close()
	t.Setenv("ANTHROPIC_BASE_URL", srv.URL)
	t.Setenv("ANTHROPIC_API_KEY", "sk-ant-api03-first-party")
	pd := providerDataFrom(t, configureProvider(t, nil))
	if pd.Platform != platform.FirstParty {
		t.Fatalf("platform = %q, want first party", pd.Platform)
	}
	if err := pd.Client.Get(context.Background(), "/v1/models", nil, nil); err != nil {
		t.Fatal(err)
	}
	if got.Get("X-Api-Key") != "sk-ant-api03-first-party" || got.Get("X-Amz-Date") != "" {
		t.Errorf("first-party request headers: x-api-key %q, x-amz-date %q", got.Get("X-Api-Key"), got.Get("X-Amz-Date"))
	}
}

// TestConfigureAWSRejects covers every configuration error of the aws block,
// each reported before any client is built.
func TestConfigureAWSRejects(t *testing.T) {
	keys := map[string]any{"region": awsTestRegion, "access_key": awsTestAccessKey, "secret_key": awsTestSecretKey}
	with := func(extra map[string]any) map[string]any {
		m := map[string]any{}
		for k, v := range keys {
			m[k] = v
		}
		for k, v := range extra {
			m[k] = v
		}
		return m
	}
	ws := tfString(awsTestWorkspace)
	// A readable file, so that the conflict is the first error reported.
	configFile := filepath.Join(t.TempDir(), "config")
	writeFile(t, configFile, "[default]\nregion = us-west-2\n")
	noDefaultProfile := filepath.Join(t.TempDir(), "config")
	writeFile(t, noDefaultProfile, fmt.Sprintf("[profile other]\naws_access_key_id = %s\naws_secret_access_key = %s\n", awsTestAccessKey, awsTestSecretKey))
	tests := []struct {
		name        string
		config      map[string]tftypes.Value
		env         map[string]string
		wantSummary string
		wantDetail  string
	}{
		{"api_key", map[string]tftypes.Value{"workspace_id": ws, "aws": awsValue(keys), "api_key": tfString("sk-ant-api03-x")}, nil, "Conflicting Platform Configuration", "aws and api_key"},
		{"admin_api_key", map[string]tftypes.Value{"workspace_id": ws, "aws": awsValue(keys), "admin_api_key": tfString("sk-ant-admin01-x")}, nil, "Conflicting Platform Configuration", "aws and admin_api_key"},
		{"auth_token", map[string]tftypes.Value{"workspace_id": ws, "aws": awsValue(keys), "auth_token": tftypes.NewValue(tftypes.String, tftypes.UnknownValue)}, nil, "Conflicting Platform Configuration", "aws and auth_token"},
		{"federation", map[string]tftypes.Value{"workspace_id": ws, "aws": awsValue(keys), "federation": federationValue(t, nil)}, nil, "Conflicting Platform Configuration", "aws and federation"},
		{"cli", map[string]tftypes.Value{"workspace_id": ws, "aws": awsValue(keys), "cli": cliValue(t, map[string]string{"profile": "admin"})}, nil, "Conflicting Platform Configuration", "aws and cli"},
		{"unknown block", map[string]tftypes.Value{"workspace_id": ws, "aws": tftypes.NewValue(tftypes.Object{AttributeTypes: awsAttrTypes}, tftypes.UnknownValue)}, nil, "Unknown AWS Configuration", "aws block"},
		{"unknown region", map[string]tftypes.Value{"workspace_id": ws, "aws": awsValue(with(map[string]any{"region": tftypes.UnknownValue}))}, nil, "Unknown AWS Configuration", "aws.region"},
		{"unknown secret", map[string]tftypes.Value{"workspace_id": ws, "aws": awsValue(with(map[string]any{"secret_key": tftypes.UnknownValue}))}, nil, "Unknown AWS Configuration", "aws.secret_key"},
		{"unknown workspace", map[string]tftypes.Value{"workspace_id": tftypes.NewValue(tftypes.String, tftypes.UnknownValue), "aws": awsValue(keys)}, nil, "Unknown Workspace Configuration", "workspace_id"},
		{"no workspace", map[string]tftypes.Value{"aws": awsValue(keys)}, map[string]string{"ANTHROPIC_WORKSPACE_ID": "wrkspc_first_party"}, "Missing Workspace", "ANTHROPIC_AWS_WORKSPACE_ID"},
		// The attribute is validated at plan time, the variable at Configure.
		{"workspace variable with a newline", map[string]tftypes.Value{"aws": awsValue(keys)}, map[string]string{"ANTHROPIC_AWS_WORKSPACE_ID": awsTestWorkspace + "\n"}, "Invalid Workspace", "ANTHROPIC_AWS_WORKSPACE_ID"},
		{"workspace variable not an ID", map[string]tftypes.Value{"aws": awsValue(keys)}, map[string]string{"ANTHROPIC_AWS_WORKSPACE_ID": "production"}, "Invalid Workspace", `got "production"`},
		{"no region", map[string]tftypes.Value{"workspace_id": ws, "aws": awsValue(map[string]any{"access_key": awsTestAccessKey, "secret_key": awsTestSecretKey})}, nil, "Missing AWS Region", "aws.region"},
		// With base_url set, only signing needs a region. A configured
		// credential signs although ANTHROPIC_AWS_API_KEY is exported.
		{"no region, profile and ANTHROPIC_AWS_API_KEY", map[string]tftypes.Value{"workspace_id": ws, "aws": awsValue(map[string]any{"profile": "p", "base_url": "https://gateway.invalid"})}, map[string]string{"ANTHROPIC_AWS_API_KEY": "k"}, "Missing AWS Region", "aws.region"},
		{"no region, access_key and ANTHROPIC_AWS_API_KEY", map[string]tftypes.Value{"workspace_id": ws, "aws": awsValue(map[string]any{"access_key": awsTestAccessKey, "secret_key": awsTestSecretKey, "base_url": "https://gateway.invalid"})}, map[string]string{"ANTHROPIC_AWS_API_KEY": "k"}, "Missing AWS Region", "aws.region"},
		{"api_key and access_key", map[string]tftypes.Value{"workspace_id": ws, "aws": awsValue(with(map[string]any{"api_key": "k"}))}, nil, "Conflicting AWS Credentials", "at most one"},
		{"profile and access_key", map[string]tftypes.Value{"workspace_id": ws, "aws": awsValue(with(map[string]any{"profile": "p"}))}, nil, "Conflicting AWS Credentials", "at most one"},
		{"access_key alone", map[string]tftypes.Value{"workspace_id": ws, "aws": awsValue(map[string]any{"region": awsTestRegion, "access_key": awsTestAccessKey})}, nil, "Incomplete AWS Credentials", "together"},
		{"session_token alone", map[string]tftypes.Value{"workspace_id": ws, "aws": awsValue(map[string]any{"region": awsTestRegion, "session_token": "t"})}, nil, "Incomplete AWS Credentials", "session_token"},
		{"unknown profile", map[string]tftypes.Value{"workspace_id": ws, "aws": awsValue(map[string]any{"region": awsTestRegion, "profile": "absent"})}, nil, "Unable to Configure Claude Platform on AWS", "absent"},
		{"assume_role and api_key", map[string]tftypes.Value{"workspace_id": ws, "aws": awsValue(map[string]any{"region": awsTestRegion, "api_key": "k", "assume_role": role()})}, nil, "Conflicting AWS Credentials", "aws.assume_role"},
		{"role session name too short", map[string]tftypes.Value{"workspace_id": ws, "aws": awsValue(with(map[string]any{"assume_role": assumeRole(map[string]any{"role_arn": awsTestRoleARN, "session_name": "x"})}))}, nil, "Invalid Role Session Name", `got "x"`},
		{"role session name too long", map[string]tftypes.Value{"workspace_id": ws, "aws": awsValue(with(map[string]any{"assume_role": assumeRole(map[string]any{"role_arn": awsTestRoleARN, "session_name": strings.Repeat("s", 65)})}))}, nil, "Invalid Role Session Name", "2 to 64"},
		{"role session name with a space", map[string]tftypes.Value{"workspace_id": ws, "aws": awsValue(with(map[string]any{"assume_role": assumeRole(map[string]any{"role_arn": awsTestRoleARN, "session_name": "run 1"})}))}, nil, "Invalid Role Session Name", `got "run 1"`},
		{"empty role session name", map[string]tftypes.Value{"workspace_id": ws, "aws": awsValue(with(map[string]any{"assume_role": assumeRole(map[string]any{"role_arn": awsTestRoleARN, "session_name": ""})}))}, nil, "Invalid Role Session Name", `got ""`},
		// A set assume_role is a role: a missing or empty role_arn fails
		// instead of falling back to the starting credentials.
		{"assume_role without role_arn", map[string]tftypes.Value{"workspace_id": ws, "aws": awsValue(with(map[string]any{"assume_role": assumeRole(map[string]any{})}))}, nil, "Invalid Role ARN", `got ""`},
		{"role_arn not an ARN", map[string]tftypes.Value{"workspace_id": ws, "aws": awsValue(with(map[string]any{"assume_role": assumeRole(map[string]any{"role_arn": "terraform-claude-platform"})}))}, nil, "Invalid Role ARN", "terraform-claude-platform"},
		{"role_arn of a user", map[string]tftypes.Value{"workspace_id": ws, "aws": awsValue(with(map[string]any{"assume_role": assumeRole(map[string]any{"role_arn": "arn:aws:iam::123456789012:user/alice"})}))}, nil, "Invalid Role ARN", "user/alice"},
		{"role_arn with a short account", map[string]tftypes.Value{"workspace_id": ws, "aws": awsValue(with(map[string]any{"assume_role": assumeRole(map[string]any{"role_arn": "arn:aws:iam::1234:role/r"})}))}, nil, "Invalid Role ARN", "1234"},
		{"role duration too short", map[string]tftypes.Value{"workspace_id": ws, "aws": awsValue(with(map[string]any{"assume_role": assumeRole(map[string]any{"role_arn": awsTestRoleARN, "duration": "14m59s"})}))}, nil, "Invalid Role Duration", "15m to 12h"},
		{"role duration too long", map[string]tftypes.Value{"workspace_id": ws, "aws": awsValue(with(map[string]any{"assume_role": assumeRole(map[string]any{"role_arn": awsTestRoleARN, "duration": "12h0m1s"})}))}, nil, "Invalid Role Duration", "15m to 12h"},
		{"role duration without a unit", map[string]tftypes.Value{"workspace_id": ws, "aws": awsValue(with(map[string]any{"assume_role": assumeRole(map[string]any{"role_arn": awsTestRoleARN, "duration": "3600"})}))}, nil, "Invalid Role Duration", `got "3600"`},
		{"negative role duration", map[string]tftypes.Value{"workspace_id": ws, "aws": awsValue(with(map[string]any{"assume_role": assumeRole(map[string]any{"role_arn": awsTestRoleARN, "duration": "-1h"})}))}, nil, "Invalid Role Duration", "15m to 12h"},
		// Overflows a time.Duration: ParseDuration refuses it rather than
		// wrapping into the range.
		{"role duration overflowing time.Duration", map[string]tftypes.Value{"workspace_id": ws, "aws": awsValue(with(map[string]any{"assume_role": assumeRole(map[string]any{"role_arn": awsTestRoleARN, "duration": "9999999h"})}))}, nil, "Invalid Role Duration", "15m to 12h"},
		{"unknown assume_role", map[string]tftypes.Value{"workspace_id": ws, "aws": awsValue(with(map[string]any{"assume_role": assumeRole(tftypes.UnknownValue)}))}, nil, "Unknown AWS Configuration", "aws.assume_role depends"},
		{"unknown role_arn", map[string]tftypes.Value{"workspace_id": ws, "aws": awsValue(with(map[string]any{"assume_role": assumeRole(map[string]any{"role_arn": tftypes.UnknownValue})}))}, nil, "Unknown AWS Configuration", "aws.assume_role.role_arn"},
		{"unknown role duration", map[string]tftypes.Value{"workspace_id": ws, "aws": awsValue(with(map[string]any{"assume_role": assumeRole(map[string]any{"role_arn": awsTestRoleARN, "duration": tftypes.UnknownValue})}))}, nil, "Unknown AWS Configuration", "aws.assume_role.duration"},
		// Read as unset, an empty list would fall back to the ambient identity.
		{"empty shared_config_files", map[string]tftypes.Value{"workspace_id": ws, "aws": awsValue(map[string]any{"region": awsTestRegion, "shared_config_files": []tftypes.Value{}})}, nil, "Invalid AWS Configuration", "at least one file"},
		{"shared_config_files and access_key", map[string]tftypes.Value{"workspace_id": ws, "aws": awsValue(with(map[string]any{"shared_config_files": []tftypes.Value{tfString(configFile)}}))}, nil, "Conflicting AWS Credentials", "shared_config_files"},
		{"empty shared_config_files path", map[string]tftypes.Value{"workspace_id": ws, "aws": awsValue(map[string]any{"region": awsTestRegion, "shared_config_files": []tftypes.Value{tfString("")}})}, nil, "Invalid AWS Configuration", "empty path"},
		{"missing shared_config_files file", map[string]tftypes.Value{"workspace_id": ws, "aws": awsValue(map[string]any{"region": awsTestRegion, "shared_config_files": []tftypes.Value{tfString("/does/not/exist")}})}, nil, "Invalid AWS Configuration", `"/does/not/exist"`},
		{"shared_config_files directory", map[string]tftypes.Value{"workspace_id": ws, "aws": awsValue(map[string]any{"region": awsTestRegion, "shared_config_files": []tftypes.Value{tfString(t.TempDir())}})}, nil, "Invalid AWS Configuration", "not a regular file"},
		// Without profile, the files' default profile is the one read, and
		// it must exist.
		{"shared_config_files without a default profile", map[string]tftypes.Value{"workspace_id": ws, "aws": awsValue(map[string]any{"region": awsTestRegion, "shared_config_files": []tftypes.Value{tfString(noDefaultProfile)}})}, nil, "Unable to Resolve AWS Credentials", "default"},
		{"unknown shared_config_files", map[string]tftypes.Value{"workspace_id": ws, "aws": awsValue(map[string]any{"region": awsTestRegion, "shared_config_files": tftypes.UnknownValue})}, nil, "Unknown AWS Configuration", "aws.shared_config_files"},
		{"no credentials anywhere", map[string]tftypes.Value{"workspace_id": ws, "aws": awsValue(map[string]any{"region": awsTestRegion})}, nil, "Unable to Configure Claude Platform on AWS", "credentials"},
	}
	// The attribute each error goes to, where it is not the aws block.
	wantPaths := map[string]string{
		"assume_role and api_key":                       "aws.assume_role",
		"role session name too long":                    "aws.assume_role.session_name",
		"assume_role without role_arn":                  "aws.assume_role.role_arn",
		"role_arn of a user":                            "aws.assume_role.role_arn",
		"role duration without a unit":                  "aws.assume_role.duration",
		"unknown assume_role":                           "aws.assume_role",
		"unknown role_arn":                              "aws.assume_role.role_arn",
		"unknown role duration":                         "aws.assume_role.duration",
		"empty shared_config_files":                     "aws.shared_config_files",
		"shared_config_files without a default profile": "aws.shared_config_files",
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			isolateAWSEnv(t)
			for k, v := range tt.env {
				t.Setenv(k, v)
			}
			p := &AnthropicProvider{version: "test"}
			resp := configureProviderInstance(t, p, tt.config)
			if !resp.Diagnostics.HasError() {
				t.Fatal("Configure succeeded")
			}
			e := resp.Diagnostics.Errors()[0]
			if e.Summary() != tt.wantSummary || !strings.Contains(e.Detail(), tt.wantDetail) {
				t.Errorf("error = %q: %q, want %q containing %q", e.Summary(), e.Detail(), tt.wantSummary, tt.wantDetail)
			}
			if want, ok := wantPaths[tt.name]; ok {
				if got := diagnosticPath(e); got != want {
					t.Errorf("error on %q, want %q", got, want)
				}
			}
			if resp.ResourceData != nil || p.configuredPlatform() != platform.FirstParty {
				t.Error("a failed Configure still served a ProviderData or recorded a platform")
			}
		})
	}
}

// capturingTransport records each request URL as the client built it, then
// answers itself: nothing leaves the process, whatever the host.
type capturingTransport struct {
	mu   sync.Mutex
	urls []string
}

func (c *capturingTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	c.mu.Lock()
	c.urls = append(c.urls, r.URL.String())
	c.mu.Unlock()
	return &http.Response{
		StatusCode: 200, Header: http.Header{"Content-Type": {"application/json"}},
		Body: io.NopCloser(strings.NewReader(`{"id":"x","data":[],"has_more":false}`)), Request: r,
	}, nil
}

// TestNewAWSClientDerivesTheGatewayURL: without base_url, every route,
// including the Admin API, goes to the regional gateway, whatever
// ANTHROPIC_BASE_URL says. The URL is captured before any network access.
func TestNewAWSClientDerivesTheGatewayURL(t *testing.T) {
	isolateAWSEnv(t)
	t.Setenv("ANTHROPIC_BASE_URL", "https://first-party.example.invalid")

	capture := &capturingTransport{}
	client, err := newAWSClient(context.Background(), anthropicaws.ClientConfig{
		AWSRegion: "eu-west-3", AWSAccessKey: awsTestAccessKey, AWSSecretAccessKey: awsTestSecretKey, WorkspaceID: awsTestWorkspace,
	}, option.WithHTTPClient(&http.Client{Transport: capture}))
	if err != nil {
		t.Fatal(err)
	}

	ctx := context.Background()
	if _, err := client.Models.Get(ctx, "claude-sonnet-5-5", anthropic.ModelGetParams{}); err != nil {
		t.Fatal(err)
	}
	if _, err := admin.NewSDKClient(client).DoRequest(ctx, "GET", "/v1/organizations/workspaces?limit=100", nil); err != nil {
		t.Fatal(err)
	}
	want := []string{
		"https://aws-external-anthropic.eu-west-3.api.aws/v1/models/claude-sonnet-5-5",
		"https://aws-external-anthropic.eu-west-3.api.aws/v1/organizations/workspaces?limit=100",
	}
	if strings.Join(capture.urls, "\n") != strings.Join(want, "\n") {
		t.Errorf("URLs = %v, want %v", capture.urls, want)
	}
}

// TestConfigureAWSGatesTheRegistry: after an aws Configure, a type the
// gateway does not serve is refused at its own Configure, while supported and
// unverified types are the real ones.
func TestConfigureAWSGatesTheRegistry(t *testing.T) {
	isolateAWSEnv(t)
	p := &AnthropicProvider{version: "test"}
	providerDataFrom(t, configureProviderInstance(t, p, map[string]tftypes.Value{
		"workspace_id": tfString(awsTestWorkspace),
		"aws":          awsValue(map[string]any{"region": awsTestRegion, "access_key": awsTestAccessKey, "secret_key": awsTestSecretKey}),
	}))

	byName := map[string]string{}
	for _, f := range p.Resources(context.Background()) {
		r := f()
		byName[resourceTypeName(r)] = fmt.Sprintf("%T", r)
	}
	if got := byName["anthropic_invite"]; got != "*provider.refusedResource" {
		t.Errorf("anthropic_invite is %s, want the unavailable stand-in", got)
	}
	for name, want := range map[string]any{
		"anthropic_workspace":  workspaces.NewWorkspaceResource(),
		"anthropic_deployment": nil, // unverified: the real type
	} {
		if strings.Contains(byName[name], "refused") {
			t.Errorf("%s is refused on AWS", name)
		}
		if want != nil && byName[name] != fmt.Sprintf("%T", want) {
			t.Errorf("%s is %s", name, byName[name])
		}
	}
}

// TestRegistryDeclaresAWSForEveryType: a type added without saying whether
// Claude Platform on AWS serves it fails here, not at a user's plan.
func TestRegistryDeclaresAWSForEveryType(t *testing.T) {
	for _, reg := range resourceRegistrations() {
		if reg.AWS.State == platform.StateUndeclared {
			t.Errorf("resource %s declares no AWS availability", resourceTypeName(reg.New()))
		}
	}
	for _, reg := range dataSourceRegistrations() {
		if reg.AWS.State == platform.StateUndeclared {
			t.Errorf("data source %s declares no AWS availability", dataSourceTypeName(reg.New()))
		}
	}
}

// fakeSTS answers AssumeRole with temporary credentials, expiring at
// creds.Expires when creds.CanExpire and in 2099 otherwise, and records the
// request; it refuses the call when creds has no access key. It is reached
// through AWS_ENDPOINT_URL_STS, which the AWS SDK reads.
type fakeSTS struct {
	srv *httptest.Server

	mu   sync.Mutex
	form url.Values
	auth string
}

func newFakeSTS(t *testing.T, creds awssdk.Credentials) *fakeSTS {
	t.Helper()
	f := &fakeSTS{}
	f.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		form, _ := url.ParseQuery(string(body))
		f.mu.Lock()
		f.form, f.auth = form, r.Header.Get("Authorization")
		f.mu.Unlock()
		if creds.AccessKeyID == "" {
			w.WriteHeader(http.StatusForbidden)
			_, _ = fmt.Fprint(w, `<ErrorResponse xmlns="https://sts.amazonaws.com/doc/2011-06-15/"><Error><Type>Sender</Type><Code>AccessDenied</Code><Message>not allowed to assume the role</Message></Error><RequestId>r</RequestId></ErrorResponse>`)
			return
		}
		expires := "2099-01-01T00:00:00Z"
		if creds.CanExpire {
			expires = creds.Expires.UTC().Format(time.RFC3339)
		}
		w.Header().Set("Content-Type", "text/xml")
		_, _ = fmt.Fprintf(w, `<AssumeRoleResponse xmlns="https://sts.amazonaws.com/doc/2011-06-15/"><AssumeRoleResult><Credentials>`+
			`<AccessKeyId>%s</AccessKeyId><SecretAccessKey>%s</SecretAccessKey><SessionToken>%s</SessionToken>`+
			`<Expiration>%s</Expiration></Credentials><AssumedRoleUser><AssumedRoleId>AROAEXAMPLE:s</AssumedRoleId>`+
			`<Arn>arn:aws:sts::123456789012:assumed-role/test-role/s</Arn></AssumedRoleUser></AssumeRoleResult>`+
			`<ResponseMetadata><RequestId>r</RequestId></ResponseMetadata></AssumeRoleResponse>`, creds.AccessKeyID, creds.SecretAccessKey, creds.SessionToken, expires)
	}))
	t.Cleanup(f.srv.Close)
	return f
}

// TestConfigureAWSAssumesRole: with assume_role, the credentials resolved from the
// chain, a profile or access_key/secret_key assume the role, and every request
// to the gateway is signed with the role's temporary credentials.
func TestConfigureAWSAssumesRole(t *testing.T) {
	t.Setenv("TEST_TFC_CONFIG_FILE", "")
	assumed := awssdk.Credentials{AccessKeyID: "ASIAASSUMEDEXAMPLE", SecretAccessKey: "assumedSecretKeyExample", SessionToken: "assumed-session-token"}
	tests := []struct {
		name      string
		block     map[string]any
		setup     func(t *testing.T)
		wantForm  map[string]string
		wantAuthK string // access key ID of the credentials that called STS
	}{
		{
			name:  "default chain",
			block: map[string]any{"assume_role": role()},
			setup: func(t *testing.T) {
				t.Helper()
				t.Setenv("AWS_ACCESS_KEY_ID", awsTestAccessKey)
				t.Setenv("AWS_SECRET_ACCESS_KEY", awsTestSecretKey)
			},
			wantForm:  map[string]string{"RoleArn": awsTestRoleARN, "RoleSessionName": "terraform-provider-anthropic", "DurationSeconds": "3600"},
			wantAuthK: awsTestAccessKey,
		},
		{
			name: "profile, session name, external ID and duration",
			block: map[string]any{
				"profile": "source",
				"assume_role": assumeRole(map[string]any{
					"role_arn": awsTestRoleARN, "session_name": "run-1", "external_id": "ext-1", "duration": "2h",
				}),
			},
			setup: func(t *testing.T) {
				t.Helper()
				writeFile(t, os.Getenv("AWS_SHARED_CREDENTIALS_FILE"), fmt.Sprintf(
					"[default]\naws_access_key_id = AKIADEFAULTWRONG\naws_secret_access_key = wrong\n\n"+
						"[source]\naws_access_key_id = %s\naws_secret_access_key = %s\n", awsTestAccessKey, awsTestSecretKey))
			},
			wantForm:  map[string]string{"RoleArn": awsTestRoleARN, "RoleSessionName": "run-1", "ExternalId": "ext-1", "DurationSeconds": "7200"},
			wantAuthK: awsTestAccessKey,
		},
		{
			name:      "access_key",
			block:     map[string]any{"access_key": awsTestAccessKey, "secret_key": awsTestSecretKey, "assume_role": role()},
			wantForm:  map[string]string{"RoleArn": awsTestRoleARN},
			wantAuthK: awsTestAccessKey,
		},
		{
			// What HCP Terraform runs provided: the run's identity in a file
			// whose path the tfc_aws_dynamic_credentials variable carries.
			name:  "shared_config_files",
			block: map[string]any{"assume_role": role()},
			setup: func(t *testing.T) {
				t.Helper()
				f := filepath.Join(t.TempDir(), "tfc-config")
				writeFile(t, f, fmt.Sprintf("[default]\naws_access_key_id = %s\naws_secret_access_key = %s\n", awsTestAccessKey, awsTestSecretKey))
				t.Setenv("TEST_TFC_CONFIG_FILE", f)
			},
			wantForm:  map[string]string{"RoleArn": awsTestRoleARN},
			wantAuthK: awsTestAccessKey,
		},
		{
			// A role is a credential source of its own: an exported
			// ANTHROPIC_AWS_API_KEY, meant for another tool, is not sent.
			name:  "role over ANTHROPIC_AWS_API_KEY",
			block: map[string]any{"assume_role": role()},
			setup: func(t *testing.T) {
				t.Helper()
				t.Setenv("AWS_ACCESS_KEY_ID", awsTestAccessKey)
				t.Setenv("AWS_SECRET_ACCESS_KEY", awsTestSecretKey)
				t.Setenv("ANTHROPIC_AWS_API_KEY", "aws-console-key-env")
			},
			wantForm:  map[string]string{"RoleArn": awsTestRoleARN},
			wantAuthK: awsTestAccessKey,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			isolateAWSEnv(t)
			exportFirstPartyEnvironment(t)
			t.Setenv("TEST_TFC_CONFIG_FILE", "")
			if tt.setup != nil {
				tt.setup(t)
			}
			sts := newFakeSTS(t, assumed)
			t.Setenv("AWS_ENDPOINT_URL_STS", sts.srv.URL)
			gw := newSigV4Gateway(t, assumed, gatewayAnswers)
			tt.block["region"] = awsTestRegion
			tt.block["base_url"] = gw.srv.URL
			if f := os.Getenv("TEST_TFC_CONFIG_FILE"); f != "" {
				tt.block["shared_config_files"] = []tftypes.Value{tfString(f)}
			}

			pd := providerDataFrom(t, configureProvider(t, map[string]tftypes.Value{
				"workspace_id": tfString(awsTestWorkspace),
				"aws":          awsValue(tt.block),
			}))
			if _, err := pd.Client.Models.Get(context.Background(), "claude-sonnet-5-5", anthropic.ModelGetParams{}); err != nil {
				t.Fatalf("request: %v", err)
			}

			sts.mu.Lock()
			defer sts.mu.Unlock()
			for k, want := range tt.wantForm {
				if got := sts.form.Get(k); got != want {
					t.Errorf("AssumeRole %s = %q, want %q", k, got, want)
				}
			}
			if !strings.Contains(sts.auth, "Credential="+tt.wantAuthK+"/") {
				t.Errorf("AssumeRole was not signed with %s: %q", tt.wantAuthK, sts.auth)
			}
			r := gw.recorded()[0]
			if r.sigErr != nil {
				t.Errorf("gateway signature with the assumed credentials: %v", r.sigErr)
			}
			if got := r.header.Get("X-Amz-Security-Token"); got != assumed.SessionToken {
				t.Errorf("x-amz-security-token = %q, want the assumed session token", got)
			}
			if r.header.Get("X-Api-Key") != "" {
				t.Errorf("a role request also carried x-api-key")
			}
		})
	}
}

// TestConfigureAWSAssumeRoleDenied: a refused AssumeRole fails Configure on
// assume_role.role_arn, before any client is built.
func TestConfigureAWSAssumeRoleDenied(t *testing.T) {
	isolateAWSEnv(t)
	sts := newFakeSTS(t, awssdk.Credentials{})
	t.Setenv("AWS_ENDPOINT_URL_STS", sts.srv.URL)
	t.Setenv("AWS_ACCESS_KEY_ID", awsTestAccessKey)
	t.Setenv("AWS_SECRET_ACCESS_KEY", awsTestSecretKey)

	p := &AnthropicProvider{version: "test"}
	resp := configureProviderInstance(t, p, map[string]tftypes.Value{
		"workspace_id": tfString(awsTestWorkspace),
		"aws":          awsValue(map[string]any{"region": awsTestRegion, "assume_role": role(), "base_url": "https://gateway.invalid"}),
	})
	if !resp.Diagnostics.HasError() {
		t.Fatal("Configure succeeded")
	}
	e := resp.Diagnostics.Errors()[0]
	if e.Summary() != "Unable to Assume Role" || !strings.Contains(e.Detail(), awsTestRoleARN) || !strings.Contains(e.Detail(), "AccessDenied") {
		t.Errorf("error = %q: %q", e.Summary(), e.Detail())
	}
	if got := diagnosticPath(e); got != "aws.assume_role.role_arn" {
		t.Errorf("error on %q, want aws.assume_role.role_arn", got)
	}
	if resp.ResourceData != nil {
		t.Error("a failed Configure still served a ProviderData")
	}
}

// TestConfigureAWSSharedConfigFilesWithoutRole: shared_config_files alone take
// the credentials from the named files, not from ~/.aws or the environment.
func TestConfigureAWSSharedConfigFilesWithoutRole(t *testing.T) {
	isolateAWSEnv(t)
	files := filepath.Join(t.TempDir(), "tfc-config")
	writeFile(t, files, fmt.Sprintf("[default]\naws_access_key_id = %s\naws_secret_access_key = %s\n", awsTestAccessKey, awsTestSecretKey))
	t.Setenv("ANTHROPIC_AWS_API_KEY", "aws-console-key-env")
	gw := newSigV4Gateway(t, awssdk.Credentials{AccessKeyID: awsTestAccessKey, SecretAccessKey: awsTestSecretKey}, gatewayAnswers)

	pd := providerDataFrom(t, configureProvider(t, map[string]tftypes.Value{
		"workspace_id": tfString(awsTestWorkspace),
		"aws": awsValue(map[string]any{
			"region": awsTestRegion, "base_url": gw.srv.URL,
			"shared_config_files": []tftypes.Value{tfString(files)},
		}),
	}))
	if _, err := pd.Client.Models.Get(context.Background(), "claude-sonnet-5-5", anthropic.ModelGetParams{}); err != nil {
		t.Fatalf("request: %v", err)
	}
	r := gw.recorded()[0]
	if r.sigErr != nil || r.header.Get("X-Api-Key") != "" {
		t.Errorf("signature = %v, x-api-key = %q: want a SigV4 request signed with the file's credentials", r.sigErr, r.header.Get("X-Api-Key"))
	}
}

// TestConfigureAWSSharedConfigFileUnreadable: a file the provider cannot read
// fails Configure, as a missing one does, instead of being skipped.
func TestConfigureAWSSharedConfigFileUnreadable(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root reads any file")
	}
	isolateAWSEnv(t)
	f := filepath.Join(t.TempDir(), "config")
	writeFile(t, f, fmt.Sprintf("[default]\naws_access_key_id = %s\naws_secret_access_key = %s\n", awsTestAccessKey, awsTestSecretKey))
	if err := os.Chmod(f, 0); err != nil {
		t.Fatal(err)
	}
	resp := configureProvider(t, map[string]tftypes.Value{
		"workspace_id": tfString(awsTestWorkspace),
		"aws":          awsValue(map[string]any{"region": awsTestRegion, "shared_config_files": []tftypes.Value{tfString(f)}}),
	})
	if !resp.Diagnostics.HasError() {
		t.Fatal("Configure succeeded")
	}
	e := resp.Diagnostics.Errors()[0]
	if e.Summary() != "Invalid AWS Configuration" || !strings.Contains(e.Detail(), f) || !strings.Contains(e.Detail(), "permission denied") {
		t.Errorf("error = %q: %q", e.Summary(), e.Detail())
	}
}

// credentialProcessConfig is a shared config file whose default profile runs
// credential_process, printing the test credentials with the given expiry.
func credentialProcessConfig(t *testing.T, expires time.Time) string {
	t.Helper()
	dir := t.TempDir()
	out := filepath.Join(dir, "credentials.json")
	writeFile(t, out, fmt.Sprintf(`{"Version":1,"AccessKeyId":%q,"SecretAccessKey":%q,"Expiration":%q}`,
		awsTestAccessKey, awsTestSecretKey, expires.UTC().Format(time.RFC3339)))
	config := filepath.Join(dir, "config")
	writeFile(t, config, fmt.Sprintf("[default]\ncredential_process = cat '%s'\n", out))
	return config
}

// TestConfigureAWSSharedConfigFilesAreTheOnlySource: with shared_config_files,
// the credentials come from the files' profile (default unless profile says
// otherwise), never from the environment's keys or web identity, AWS_PROFILE,
// AWS_SHARED_CREDENTIALS_FILE or ~/.aws/credentials, which the AWS SDK would
// otherwise rank before or merge over the named files.
func TestConfigureAWSSharedConfigFilesAreTheOnlySource(t *testing.T) {
	right := fmt.Sprintf("aws_access_key_id = %s\naws_secret_access_key = %s\n", awsTestAccessKey, awsTestSecretKey)
	wrong := "aws_access_key_id = AKIAAMBIENTWRONG\naws_secret_access_key = ambientWrongSecret\n"
	tests := []struct {
		name  string
		block map[string]any
		// file returns the path of the named file.
		file  func(t *testing.T) string
		setup func(t *testing.T)
	}{
		{
			name: "static keys over environment keys",
			file: func(t *testing.T) string {
				t.Helper()
				f := filepath.Join(t.TempDir(), "config")
				writeFile(t, f, "[default]\n"+right)
				return f
			},
		},
		{
			name: "credential_process over environment keys",
			file: func(t *testing.T) string { t.Helper(); return credentialProcessConfig(t, time.Now().Add(time.Hour)) },
		},
		{
			name: "default profile over AWS_PROFILE",
			file: func(t *testing.T) string {
				t.Helper()
				f := filepath.Join(t.TempDir(), "config")
				writeFile(t, f, "[default]\n"+right+"\n[profile other]\n"+wrong)
				return f
			},
			setup: func(t *testing.T) { t.Helper(); t.Setenv("AWS_PROFILE", "other") },
		},
		{
			name:  "profile over AWS_SHARED_CREDENTIALS_FILE",
			block: map[string]any{"profile": "named"},
			file: func(t *testing.T) string {
				t.Helper()
				f := filepath.Join(t.TempDir(), "config")
				writeFile(t, f, "[default]\n"+wrong+"\n[profile named]\n"+right)
				return f
			},
			setup: func(t *testing.T) {
				t.Helper()
				writeFile(t, os.Getenv("AWS_SHARED_CREDENTIALS_FILE"), "[default]\n"+wrong+"\n[named]\n"+wrong)
			},
		},
		{
			name: "static keys over web identity",
			file: func(t *testing.T) string {
				t.Helper()
				f := filepath.Join(t.TempDir(), "config")
				writeFile(t, f, "[default]\n"+right)
				return f
			},
			setup: func(t *testing.T) {
				t.Helper()
				token := filepath.Join(t.TempDir(), "token")
				writeFile(t, token, "web-identity-token")
				t.Setenv("AWS_ACCESS_KEY_ID", "")
				t.Setenv("AWS_SECRET_ACCESS_KEY", "")
				t.Setenv("AWS_WEB_IDENTITY_TOKEN_FILE", token)
				t.Setenv("AWS_ROLE_ARN", awsTestRoleARN)
				trap := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					t.Errorf("web identity sent to STS: %s %s", r.Method, r.URL)
					w.WriteHeader(http.StatusTeapot)
				}))
				t.Cleanup(trap.Close)
				t.Setenv("AWS_ENDPOINT_URL_STS", trap.URL)
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			isolateAWSEnv(t)
			exportFirstPartyEnvironment(t)
			// Ambient credentials a run might carry for another tool.
			t.Setenv("AWS_ACCESS_KEY_ID", "AKIAAMBIENTWRONG")
			t.Setenv("AWS_SECRET_ACCESS_KEY", "ambientWrongSecret")
			writeFile(t, os.Getenv("AWS_SHARED_CREDENTIALS_FILE"), "[default]\n"+wrong)
			if tt.setup != nil {
				tt.setup(t)
			}
			gw := newSigV4Gateway(t, awssdk.Credentials{AccessKeyID: awsTestAccessKey, SecretAccessKey: awsTestSecretKey}, gatewayAnswers)
			block := map[string]any{"region": awsTestRegion, "base_url": gw.srv.URL, "shared_config_files": []tftypes.Value{tfString(tt.file(t))}}
			maps.Copy(block, tt.block)

			pd := providerDataFrom(t, configureProvider(t, map[string]tftypes.Value{
				"workspace_id": tfString(awsTestWorkspace),
				"aws":          awsValue(block),
			}))
			if _, err := pd.Client.Models.Get(context.Background(), "claude-sonnet-5-5", anthropic.ModelGetParams{}); err != nil {
				t.Fatalf("request: %v", err)
			}
			if r := gw.recorded()[0]; r.sigErr != nil {
				t.Errorf("want a request signed with the named file's credentials: %v", r.sigErr)
			}
		})
	}
}

// TestConfigureAWSSharedConfigFilesExpandHome: a leading ~ names the home
// directory, as in the AWS provider; the AWS SDK itself does not expand it.
func TestConfigureAWSSharedConfigFilesExpandHome(t *testing.T) {
	isolateAWSEnv(t)
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeFile(t, filepath.Join(home, "tfc-config"), fmt.Sprintf("[default]\naws_access_key_id = %s\naws_secret_access_key = %s\n", awsTestAccessKey, awsTestSecretKey))
	gw := newSigV4Gateway(t, awssdk.Credentials{AccessKeyID: awsTestAccessKey, SecretAccessKey: awsTestSecretKey}, gatewayAnswers)

	pd := providerDataFrom(t, configureProvider(t, map[string]tftypes.Value{
		"workspace_id": tfString(awsTestWorkspace),
		"aws": awsValue(map[string]any{
			"region": awsTestRegion, "base_url": gw.srv.URL,
			"shared_config_files": []tftypes.Value{tfString("~/tfc-config")},
		}),
	}))
	if _, err := pd.Client.Models.Get(context.Background(), "claude-sonnet-5-5", anthropic.ModelGetParams{}); err != nil {
		t.Fatalf("request: %v", err)
	}
	if r := gw.recorded()[0]; r.sigErr != nil {
		t.Errorf("signature: %v", r.sigErr)
	}
}

// TestConfigureAWSCredentialsAboutToExpire: credentials resolved from the files
// are handed to the SDK client as static ones and never refreshed, so
// credentials with less than 5 minutes left fail Configure, naming the expiry.
func TestConfigureAWSCredentialsAboutToExpire(t *testing.T) {
	isolateAWSEnv(t)
	expires := time.Now().Add(time.Minute)
	resp := configureProvider(t, map[string]tftypes.Value{
		"workspace_id": tfString(awsTestWorkspace),
		"aws": awsValue(map[string]any{
			"region": awsTestRegion, "base_url": "https://gateway.invalid",
			"shared_config_files": []tftypes.Value{tfString(credentialProcessConfig(t, expires))},
		}),
	})
	if !resp.Diagnostics.HasError() {
		t.Fatal("Configure succeeded")
	}
	e := resp.Diagnostics.Errors()[0]
	if e.Summary() != "Unable to Resolve AWS Credentials" || !strings.Contains(e.Detail(), expires.UTC().Format(time.RFC3339)) ||
		!strings.Contains(e.Detail(), "duration_seconds") {
		t.Errorf("error = %q: %q", e.Summary(), e.Detail())
	}
	if got := diagnosticPath(e); got != "aws.shared_config_files" {
		t.Errorf("error on %q, want aws.shared_config_files", got)
	}
}

// TestConfigureAWSCredentialErrorAttribute: a failure to resolve the
// credentials goes to the attribute of the stage that failed. The starting
// credentials go to where they come from (shared_config_files, else profile,
// else the block), with or without a role; only the AssumeRole call goes to
// assume_role.role_arn, and the lifetime of the role's credentials to
// assume_role.duration.
func TestConfigureAWSCredentialErrorAttribute(t *testing.T) {
	noDefaultProfile := func(t *testing.T) string {
		t.Helper()
		f := filepath.Join(t.TempDir(), "config")
		writeFile(t, f, fmt.Sprintf("[profile other]\naws_access_key_id = %s\naws_secret_access_key = %s\n", awsTestAccessKey, awsTestSecretKey))
		return f
	}
	failingProcess := func(t *testing.T) string {
		t.Helper()
		f := filepath.Join(t.TempDir(), "config")
		writeFile(t, f, "[default]\ncredential_process = false\n")
		return f
	}
	keys := func(t *testing.T) {
		t.Helper()
		t.Setenv("AWS_ACCESS_KEY_ID", awsTestAccessKey)
		t.Setenv("AWS_SECRET_ACCESS_KEY", awsTestSecretKey)
	}
	tests := []struct {
		name        string
		block       map[string]any
		files       func(t *testing.T) string
		setup       func(t *testing.T)
		sts         awssdk.Credentials
		wantSummary string
		wantPath    string
		wantDetail  string
	}{
		{name: "files and role, no default profile", block: map[string]any{"assume_role": role()}, files: noDefaultProfile,
			wantSummary: "Unable to Resolve AWS Credentials", wantPath: "aws.shared_config_files", wantDetail: "load the AWS configuration"},
		{name: "files, failing credential_process", files: failingProcess,
			wantSummary: "Unable to Resolve AWS Credentials", wantPath: "aws.shared_config_files", wantDetail: "retrieve the AWS credentials"},
		{name: "files and role, failing credential_process", block: map[string]any{"assume_role": role()}, files: failingProcess,
			wantSummary: "Unable to Resolve AWS Credentials", wantPath: "aws.shared_config_files", wantDetail: "retrieve the AWS credentials"},
		{name: "absent profile and role", block: map[string]any{"profile": "absent", "assume_role": role()},
			wantSummary: "Unable to Resolve AWS Credentials", wantPath: "aws.profile", wantDetail: "absent"},
		{name: "role, no credentials anywhere", block: map[string]any{"assume_role": role()},
			wantSummary: "Unable to Resolve AWS Credentials", wantPath: "aws", wantDetail: "retrieve the AWS credentials"},
		{name: "role denied", block: map[string]any{"assume_role": role()}, setup: keys,
			wantSummary: "Unable to Assume Role", wantPath: "aws.assume_role.role_arn", wantDetail: "AccessDenied"},
		{name: "chained role refused over one hour", block: map[string]any{"assume_role": assumeRole(map[string]any{"role_arn": awsTestRoleARN, "duration": "2h"})},
			setup:       func(t *testing.T) { t.Helper(); keys(t); t.Setenv("AWS_SESSION_TOKEN", "starting-session-token") },
			wantSummary: "Unable to Assume Role", wantPath: "aws.assume_role.role_arn", wantDetail: "lower aws.assume_role.duration"},
		{name: "access keys and role, AWS_PROFILE names a missing profile",
			block:       map[string]any{"access_key": awsTestAccessKey, "secret_key": awsTestSecretKey, "assume_role": role()},
			setup:       func(t *testing.T) { t.Helper(); t.Setenv("AWS_PROFILE", "absent") },
			wantSummary: "Unable to Resolve AWS Credentials", wantPath: "aws", wantDetail: "unset AWS_PROFILE"},
		{name: "role credentials about to expire", block: map[string]any{"assume_role": role()}, setup: keys,
			sts:         awssdk.Credentials{AccessKeyID: "ASIAASSUMEDEXAMPLE", SecretAccessKey: "s", SessionToken: "t", CanExpire: true, Expires: time.Now().Add(time.Minute)},
			wantSummary: "Unable to Assume Role", wantPath: "aws.assume_role.duration", wantDetail: "raise aws.assume_role.duration"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			isolateAWSEnv(t)
			if tt.setup != nil {
				tt.setup(t)
			}
			sts := newFakeSTS(t, tt.sts)
			t.Setenv("AWS_ENDPOINT_URL_STS", sts.srv.URL)
			block := map[string]any{"region": awsTestRegion, "base_url": "https://gateway.invalid"}
			maps.Copy(block, tt.block)
			if tt.files != nil {
				block["shared_config_files"] = []tftypes.Value{tfString(tt.files(t))}
			}
			resp := configureProvider(t, map[string]tftypes.Value{"workspace_id": tfString(awsTestWorkspace), "aws": awsValue(block)})
			if !resp.Diagnostics.HasError() {
				t.Fatal("Configure succeeded")
			}
			e := resp.Diagnostics.Errors()[0]
			if e.Summary() != tt.wantSummary || !strings.Contains(e.Detail(), tt.wantDetail) {
				t.Errorf("error = %q: %q, want %q containing %q", e.Summary(), e.Detail(), tt.wantSummary, tt.wantDetail)
			}
			if got := diagnosticPath(e); got != tt.wantPath {
				t.Errorf("error on %q, want %q", got, tt.wantPath)
			}
		})
	}
}

func TestCheckCredentialLifetime(t *testing.T) {
	now := time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)
	for _, tt := range []struct {
		name    string
		creds   awssdk.Credentials
		wantErr bool
	}{
		{"cannot expire", awssdk.Credentials{}, false},
		{"already expired", awssdk.Credentials{CanExpire: true, Expires: now.Add(-time.Minute)}, true},
		{"just under 5 minutes", awssdk.Credentials{CanExpire: true, Expires: now.Add(5*time.Minute - time.Second)}, true},
		{"5 minutes", awssdk.Credentials{CanExpire: true, Expires: now.Add(5 * time.Minute)}, false},
		// What a profile that assumes a role gets by default.
		{"15 minutes", awssdk.Credentials{CanExpire: true, Expires: now.Add(15 * time.Minute)}, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if err := checkCredentialLifetime(tt.creds, now, "the hint"); (err != nil) != tt.wantErr {
				t.Errorf("checkCredentialLifetime = %v, want error %v", err, tt.wantErr)
			}
		})
	}
}

// TestConfigureAWSAssumeRoleTimesOut: an STS endpoint that never answers fails
// Configure on assume_role.role_arn once the AssumeRole timeout has passed,
// saying so. configureAWS takes the timeout, so the test passes a short one.
func TestConfigureAWSAssumeRoleTimesOut(t *testing.T) {
	isolateAWSEnv(t)
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
		case <-release:
		}
	}))
	t.Cleanup(srv.Close)
	// Runs before srv.Close, which waits for the handlers.
	t.Cleanup(func() { close(release) })
	t.Setenv("AWS_ENDPOINT_URL_STS", srv.URL)
	t.Setenv("AWS_ACCESS_KEY_ID", awsTestAccessKey)
	t.Setenv("AWS_SECRET_ACCESS_KEY", awsTestSecretKey)

	data := awsProviderModel(t, map[string]tftypes.Value{
		"workspace_id": tfString(awsTestWorkspace),
		"aws":          awsValue(map[string]any{"region": awsTestRegion, "assume_role": role(), "base_url": "https://gateway.invalid"}),
	})
	_, diags := configureAWS(context.Background(), data, 50*time.Millisecond)
	if !diags.HasError() {
		t.Fatal("configureAWS succeeded")
	}
	e := diags.Errors()[0]
	if e.Summary() != "Unable to Assume Role" || !strings.Contains(e.Detail(), "timed out after 50ms") || !strings.Contains(e.Detail(), awsTestRoleARN) {
		t.Errorf("error = %q: %q", e.Summary(), e.Detail())
	}
	if got := diagnosticPath(e); got != "aws.assume_role.role_arn" {
		t.Errorf("error on %q, want aws.assume_role.role_arn", got)
	}
}

// awsProviderModel decodes a provider configuration holding attrs, every other
// attribute null, as Configure does, for tests that call configureAWS.
func awsProviderModel(t *testing.T, attrs map[string]tftypes.Value) AnthropicProviderModel {
	t.Helper()
	ctx := context.Background()
	schemaResp := &provider.SchemaResponse{}
	(&AnthropicProvider{version: "test"}).Schema(ctx, provider.SchemaRequest{}, schemaResp)
	objType, ok := schemaResp.Schema.Type().TerraformType(ctx).(tftypes.Object)
	if !ok {
		t.Fatal("provider schema is not an object type")
	}
	values := make(map[string]tftypes.Value, len(objType.AttributeTypes))
	for name, attrType := range objType.AttributeTypes {
		if v, found := attrs[name]; found {
			values[name] = v
			continue
		}
		values[name] = tftypes.NewValue(attrType, nil)
	}
	var data AnthropicProviderModel
	config := tfsdk.Config{Schema: schemaResp.Schema, Raw: tftypes.NewValue(objType, values)}
	if diags := config.Get(ctx, &data); diags.HasError() {
		t.Fatal(diags)
	}
	return data
}

// diagnosticPath is the attribute path of a diagnostic, "" when it has none.
func diagnosticPath(d diag.Diagnostic) string {
	if withPath, ok := d.(diag.DiagnosticWithPath); ok {
		return withPath.Path().String()
	}
	return ""
}
