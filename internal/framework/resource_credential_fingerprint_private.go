// Copyright © 2026 Ping Identity Corporation

package framework

import (
	"context"
	"encoding/json"

	"github.com/hashicorp/terraform-plugin-framework/diag"
)

const (
	managedCredentialHashPrivateKey            = "managed_credential_hash"
	credentialHashDriftPrivateKey              = "credential_hash_drift"
	credentialInitialRotationPendingPrivateKey = "credential_initial_rotation_pending"
)

type credentialFingerprintPrivateState interface {
	GetKey(context.Context, string) ([]byte, diag.Diagnostics)
	SetKey(context.Context, string, []byte) diag.Diagnostics
}

// RecordManagedCredentialHash records the fingerprint from a successfully managed credential write, not one obtained from a subsequent ordinary read.
// Supported writes include generation, rotation, and applying a configured credential. It completes any pending initial rotation.
// APIs that do not expose credential fingerprints retain their existing behavior.
// TODO: Remove generation-fingerprint compatibility once all deployed APIs provide hashes.
func RecordManagedCredentialHash(ctx context.Context, privateState credentialFingerprintPrivateState, hash *string, ok bool) diag.Diagnostics {
	var diags diag.Diagnostics
	if privateState == nil {
		return diags
	}

	diags.Append(privateState.SetKey(ctx, credentialInitialRotationPendingPrivateKey, nil)...)
	if diags.HasError() || !ok || hash == nil || *hash == "" {
		return diags
	}

	diags.Append(setCredentialHash(ctx, privateState, managedCredentialHashPrivateKey, *hash)...)
	if !diags.HasError() {
		diags.Append(privateState.SetKey(ctx, credentialHashDriftPrivateKey, nil)...)
	}
	return diags
}

// RecordObservedCredentialHash compares an API fingerprint against the last provider-managed fingerprint.
// Existing public hash state is used for the initial baseline after a provider upgrade. A first
// observed fingerprint without any baseline is adopted but schedules one initial rotation, including
// after import. This establishes a provider-known credential regardless of unknowable earlier rotation history.
func RecordObservedCredentialHash(ctx context.Context, privateState credentialFingerprintPrivateState, priorPublicHash string, observedHash *string, observedHashOk bool) diag.Diagnostics {
	var diags diag.Diagnostics
	if privateState == nil {
		return diags
	}

	managedHash, d := getCredentialHash(ctx, privateState, managedCredentialHashPrivateKey)
	diags.Append(d...)
	if diags.HasError() {
		return diags
	}

	if managedHash == "" {
		managedHash = priorPublicHash
		pendingInitialRotation := false
		if managedHash == "" && observedHashOk && observedHash != nil {
			managedHash = *observedHash
			pendingInitialRotation = true
		}
		if managedHash == "" {
			return diags
		}
		diags.Append(setCredentialHash(ctx, privateState, managedCredentialHashPrivateKey, managedHash)...)
		if diags.HasError() {
			return diags
		}
		if pendingInitialRotation {
			diags.Append(privateState.SetKey(ctx, credentialHashDriftPrivateKey, nil)...)
			if diags.HasError() {
				return diags
			}
			diags.Append(setCredentialHash(ctx, privateState, credentialInitialRotationPendingPrivateKey, *observedHash)...)
			return diags
		}
	}

	// Older APIs can omit the fingerprint entirely.
	// TODO: Remove this missing-fingerprint case after full rollout. Keep baseline initialization and initial rotation for imports and older Terraform state.
	if !observedHashOk || observedHash == nil || *observedHash == "" {
		return diags
	}

	if managedHash == *observedHash {
		diags.Append(privateState.SetKey(ctx, credentialHashDriftPrivateKey, nil)...)
	} else {
		diags.Append(setCredentialHash(ctx, privateState, credentialHashDriftPrivateKey, *observedHash)...)
	}
	return diags
}

// HasCredentialHashDrift reports whether the latest known remote fingerprint differs from the managed fingerprint.
func HasCredentialHashDrift(ctx context.Context, privateState credentialFingerprintPrivateState) (bool, diag.Diagnostics) {
	if privateState == nil {
		return false, nil
	}

	driftedHash, diags := getCredentialHash(ctx, privateState, credentialHashDriftPrivateKey)
	return driftedHash != "", diags
}

// RequiresCredentialRotation reports either a known hash mismatch or a pending initial rotation after first hash observation.
func RequiresCredentialRotation(ctx context.Context, privateState credentialFingerprintPrivateState) (bool, diag.Diagnostics) {
	if privateState == nil {
		return false, nil
	}

	pendingHash, diags := getCredentialHash(ctx, privateState, credentialInitialRotationPendingPrivateKey)
	if diags.HasError() {
		return false, diags
	}

	hashDrift, d := HasCredentialHashDrift(ctx, privateState)
	diags.Append(d...)
	return pendingHash != "" || hashDrift, diags
}

func getCredentialHash(ctx context.Context, privateState credentialFingerprintPrivateState, key string) (string, diag.Diagnostics) {
	var diags diag.Diagnostics
	value, d := privateState.GetKey(ctx, key)
	diags.Append(d...)
	if len(value) == 0 || diags.HasError() {
		return "", diags
	}

	var hash string
	if err := json.Unmarshal(value, &hash); err != nil {
		diags.AddError("Invalid credential fingerprint private state", err.Error())
		return "", diags
	}
	return hash, diags
}

func setCredentialHash(ctx context.Context, privateState credentialFingerprintPrivateState, key, hash string) diag.Diagnostics {
	var diags diag.Diagnostics
	value, err := json.Marshal(hash)
	if err != nil {
		diags.AddError("Unable to record credential fingerprint", err.Error())
		return diags
	}
	return privateState.SetKey(ctx, key, value)
}
