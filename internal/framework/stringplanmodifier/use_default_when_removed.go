// Copyright © 2026 Ping Identity Corporation

// Influenced from github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier/*

package stringplanmodifier

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// UseDefaultWhenRemoved returns a plan modifier that plans the given default
// value when the field is removed from the configuration but a non-default
// value is present in state (i.e. a previously configured value is being
// cleared, restoring the default).
//
// This is intended for optional and computed fields where the remote system
// echoes an effective default value: rather than omitting the field on update
// (which the remote system may reject once a value has been set), the plan
// resolves to the default so the default is explicitly re-sent.
func UseDefaultWhenRemoved(defaultValue string) planmodifier.String {
	return useDefaultWhenRemovedModifier{
		defaultValue: defaultValue,
	}
}

type useDefaultWhenRemovedModifier struct {
	defaultValue string
}

func (m useDefaultWhenRemovedModifier) Description(_ context.Context) string {
	return fmt.Sprintf("When the field is removed from the configuration, the default value %q is restored.", m.defaultValue)
}

func (m useDefaultWhenRemovedModifier) MarkdownDescription(ctx context.Context) string {
	return m.Description(ctx)
}

func (m useDefaultWhenRemovedModifier) PlanModifyString(_ context.Context, req planmodifier.StringRequest, resp *planmodifier.StringResponse) {
	// Do nothing on resource creation.
	if req.State.Raw.IsNull() {
		return
	}

	// Do nothing on resource destroy.
	if req.Plan.Raw.IsNull() {
		return
	}

	// Only relevant when the field is removed from the configuration.
	if !req.ConfigValue.IsNull() {
		return
	}

	// Nothing stored in state to restore from.
	if req.StateValue.IsNull() || req.StateValue.IsUnknown() {
		return
	}

	// The stored value is already the default, so there is nothing to restore;
	// keeping the state value avoids a spurious update.
	if req.StateValue.ValueString() == m.defaultValue {
		return
	}

	resp.PlanValue = types.StringValue(m.defaultValue)
}
