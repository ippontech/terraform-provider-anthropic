// Copyright (c) Ippon
// SPDX-License-Identifier: MPL-2.0

package skills

import (
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	providerrors "github.com/ippontech/terraform-provider-anthropic/internal/errors"
	providerdata "github.com/ippontech/terraform-provider-anthropic/internal/providerdata"
	provretry "github.com/ippontech/terraform-provider-anthropic/internal/retry"
)

// Ensure provider defined types fully satisfy framework interfaces.
var _ resource.Resource = &SkillResource{}
var _ resource.ResourceWithImportState = &SkillResource{}

func NewSkillResource() resource.Resource {
	return &SkillResource{}
}

// SkillResource defines the resource implementation.
type SkillResource struct {
	client *anthropic.Client
}

// SkillResourceModel describes the resource data model.
type SkillResourceModel struct {
	ID            types.String `tfsdk:"id"`
	DisplayTitle  types.String `tfsdk:"display_title"`
	Files         types.List   `tfsdk:"files"`
	ForceDestroy  types.Bool   `tfsdk:"force_destroy"`
	CreatedAt     types.String `tfsdk:"created_at"`
	UpdatedAt     types.String `tfsdk:"updated_at"`
	LatestVersion types.String `tfsdk:"latest_version"`
	Source        types.String `tfsdk:"source"`
}

func (r *SkillResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_skill"
}

func (r *SkillResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Creates and manages a custom Skill on the Anthropic platform (beta). " +
			"Skills are uploaded from local files and can be attached to Managed Agents.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Unique skill identifier assigned by the API.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"display_title": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Human-readable display title for the skill. Not included in the prompt sent to the model.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"files": schema.ListAttribute{
				Required:            true,
				ElementType:         types.StringType,
				MarkdownDescription: "Local file paths to upload for the skill. Must include a `SKILL.md` file at the root of the directory. The directory the paths share is the bundle, and only its regular files are read: a path that is a symbolic link, lies below a symlinked directory of the bundle, or names a special file fails the apply before anything is uploaded, and so does a bundle whose directory, or a directory leading to it from the tree Terraform runs in, is a symbolic link, so that a symbolic link planted in a vendored skill cannot send a file from outside the bundle. Replace such a link with a copy of its target. Hard links are not detected.",
				PlanModifiers:       []planmodifier.List{listplanmodifier.RequiresReplace()},
				Validators:          []validator.List{listvalidator.SizeAtLeast(1)},
			},
			"force_destroy": schema.BoolAttribute{
				Optional: true,
				Computed: true,
				Default:  booldefault.StaticBool(false),
				MarkdownDescription: "When `true`, all skill versions are deleted before the skill is destroyed, " +
					"allowing Terraform to remove a skill that still has versions. " +
					"Defaults to `false`. Set to `true` only if you intend for all versions to be permanently deleted.\n\n" +
					"~> **Note:** This only deletes versions when the skill is destroyed, not when setting this parameter to `true`. " +
					"Once this parameter is set to `true`, there must be a successful `terraform apply` run before a destroy is required " +
					"to update this value in the resource state. Without a successful `terraform apply` after this parameter is set, " +
					"this flag will have no effect. If setting this field in the same operation that would require replacing the skill " +
					"or destroying the skill, this flag will not work. Additionally, when importing a skill, a successful `terraform apply` " +
					"is required to set this value in state before it will take effect on a destroy operation.",
			},
			"created_at": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "ISO 8601 timestamp of when the skill was created.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"updated_at": schema.StringAttribute{
				Computed:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
				MarkdownDescription: "ISO 8601 timestamp of when the skill was last updated.",
			},
			"latest_version": schema.StringAttribute{
				Computed:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
				MarkdownDescription: "The latest version identifier for the skill.",
			},
			"source": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Source of the skill. For user-created skills this is `\"custom\"`.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

func (r *SkillResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	pd, ok := req.ProviderData.(*providerdata.ProviderData)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf("Expected *providerdata.ProviderData, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)
		return
	}

	if !providerrors.RequireResourceAPIClient(pd.Client, &resp.Diagnostics) {
		return
	}

	r.client = pd.Client
}

func (r *SkillResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data SkillResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var filePaths []string
	resp.Diagnostics.Append(data.Files.ElementsAs(ctx, &filePaths, false)...)
	if resp.Diagnostics.HasError() {
		return
	}

	bundleRoot, dirName, err := provretry.DeriveBundleRoot(filePaths)
	if err != nil {
		resp.Diagnostics.AddError("Invalid skill bundle", err.Error())
		return
	}

	skill, err := provretry.MultipartUpload(ctx, filePaths, bundleRoot, dirName, func(files []io.Reader) (betaSkill, error) {
		params := anthropic.BetaSkillNewParams{Files: files, Betas: skillsBetas()}
		if !data.DisplayTitle.IsNull() && !data.DisplayTitle.IsUnknown() {
			// Beta field name, sent as a multipart extra field: see skill_beta_shape.go.
			params.SetExtraFields(map[string]any{skillDisplayTitleField: data.DisplayTitle.ValueString()})
		}
		res, err := r.client.Beta.Skills.New(ctx, params)
		if err != nil {
			return betaSkill{}, err
		}
		return decodeBetaSkill(res.RawJSON()), nil
	})
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to create skill: %s", err))
		return
	}

	mapSkillNewResponseToState(skill, &data)

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *SkillResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data SkillResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	res, err := r.client.Beta.Skills.Get(ctx, data.ID.ValueString(), anthropic.BetaSkillGetParams{Betas: skillsBetas()})
	if err != nil {
		var apierr *anthropic.Error
		if errors.As(err, &apierr) && apierr.StatusCode == 404 {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read skill: %s", err))
		return
	}
	skill := decodeBetaSkill(res.RawJSON())

	mapSkillGetResponseToState(skill, &data)

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// Update only persists force_destroy, the one attribute that does not force
// replacement; it makes no API call, so the API-owned attributes keep their
// prior values.
func (r *SkillResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state SkillResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	state.ForceDestroy = plan.ForceDestroy
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *SkillResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data SkillResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	skillID := data.ID.ValueString()

	// The API requires all versions to be deleted before the skill itself can be deleted.
	// Only do this when force_destroy = true; otherwise surface the API error so the
	// user is aware that versions exist and must be removed explicitly.
	if data.ForceDestroy.ValueBool() {
		iter := r.client.Beta.Skills.Versions.ListAutoPaging(ctx, skillID, anthropic.BetaSkillVersionListParams{Betas: skillsBetas()})
		for iter.Next() {
			v := decodeBetaSkillVersion(iter.Current().RawJSON())
			_, err := r.client.Beta.Skills.Versions.Delete(ctx, v.Version, anthropic.BetaSkillVersionDeleteParams{SkillID: skillID, Betas: skillsBetas()})
			if err != nil {
				var apierr *anthropic.Error
				if errors.As(err, &apierr) && apierr.StatusCode == 404 {
					continue
				}
				resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to delete skill version %s: %s", v.Version, err))
				return
			}
		}
		if err := iter.Err(); err != nil {
			resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to list skill versions for deletion: %s", err))
			return
		}
	}

	_, err := r.client.Beta.Skills.Delete(ctx, skillID, anthropic.BetaSkillDeleteParams{Betas: skillsBetas()})
	if err != nil {
		var apierr *anthropic.Error
		if errors.As(err, &apierr) && apierr.StatusCode == 404 {
			// Already gone — treat as success.
			return
		}
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to delete skill: %s", err))
		return
	}
}

func (r *SkillResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// ============================================================================
// Helper functions
// ============================================================================

func mapSkillNewResponseToState(skill betaSkill, data *SkillResourceModel) {
	data.ID = types.StringValue(skill.ID)
	data.CreatedAt = types.StringValue(skill.CreatedAt)
	data.UpdatedAt = types.StringValue(skill.UpdatedAt)
	data.LatestVersion = types.StringValue(skill.LatestVersion)
	data.Source = types.StringValue(skill.Source)

	// Only adopt display_title from the API if the user explicitly set it in config;
	// otherwise leave the plan/state value (null) to avoid drift on subsequent plans.
	if !data.DisplayTitle.IsNull() {
		if skill.DisplayTitle != "" {
			data.DisplayTitle = types.StringValue(skill.DisplayTitle)
		} else {
			data.DisplayTitle = types.StringNull()
		}
	}
	// Do NOT update Files — the API does not return file paths (they are ForceNew).
}

func mapSkillGetResponseToState(skill betaSkill, data *SkillResourceModel) {
	// Detect import context: during a fresh import the state has only the ID,
	// so created_at is null. We use this to decide whether to always populate
	// display_title from the API (import) or only when the user has it configured
	// (normal read — to avoid unintended plan drift).
	isImport := data.CreatedAt.IsNull()

	data.ID = types.StringValue(skill.ID)
	data.CreatedAt = types.StringValue(skill.CreatedAt)
	data.UpdatedAt = types.StringValue(skill.UpdatedAt)
	data.LatestVersion = types.StringValue(skill.LatestVersion)
	data.Source = types.StringValue(skill.Source)

	if !data.DisplayTitle.IsNull() || isImport {
		if skill.DisplayTitle != "" {
			data.DisplayTitle = types.StringValue(skill.DisplayTitle)
		} else {
			data.DisplayTitle = types.StringNull()
		}
	}
	// Do NOT update Files — the API does not return file paths (they are ForceNew).
}
