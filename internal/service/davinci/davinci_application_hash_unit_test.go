// Copyright © 2026 Ping Identity Corporation

package davinci

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/pingidentity/pingone-go-client/pingone"
)

func TestDavinciApplicationAbsentParentsResolveNewHashes(t *testing.T) {
	state := davinciApplicationResourceModel{
		ApiKey: davinciApplicationApiKeyDefault,
		Oauth:  davinciApplicationOauthDefault,
	}
	response := &pingone.DaVinciApplicationResponse{Id: "application-id", Name: "application-name"}

	if diags := state.readClientResponse(response, types.StringNull(), types.StringNull()); diags.HasError() {
		t.Fatalf("map application without credential parents: %v", diags)
	}

	if state.ApiKey.Attributes()["value_hash"].IsUnknown() || !state.ApiKey.Attributes()["value_hash"].IsNull() {
		t.Fatalf("expected a known null API key hash, got %v", state.ApiKey.Attributes()["value_hash"])
	}
	if state.Oauth.Attributes()["client_secret_hash"].IsUnknown() || !state.Oauth.Attributes()["client_secret_hash"].IsNull() {
		t.Fatalf("expected a known null client secret hash, got %v", state.Oauth.Attributes()["client_secret_hash"])
	}
	if state.ApiKey.Attributes()["enabled"].(types.Bool).ValueBool() != true {
		t.Fatal("expected planned API key metadata to be preserved")
	}
}

func TestDavinciApplicationKeyAbsentParentResolvesNewHash(t *testing.T) {
	state := davinciApplicationKeyResourceModel{
		ApiKey: davinciApplicationApiKeyDefault,
	}
	response := &pingone.DaVinciApplicationResponse{Id: "application-id"}

	if diags := state.readClientResponse(response, types.StringNull()); diags.HasError() {
		t.Fatalf("map application key without its parent: %v", diags)
	}

	if state.ApiKey.Attributes()["value_hash"].IsUnknown() || !state.ApiKey.Attributes()["value_hash"].IsNull() {
		t.Fatalf("expected a known null API key hash, got %v", state.ApiKey.Attributes()["value_hash"])
	}
}
