// Copyright © 2026 Ping Identity Corporation

package framework

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
)

type recordingCredentialFingerprintPrivateState struct {
	values map[string][]byte
}

func (s *recordingCredentialFingerprintPrivateState) GetKey(_ context.Context, key string) ([]byte, diag.Diagnostics) {
	return append([]byte(nil), s.values[key]...), nil
}

func (s *recordingCredentialFingerprintPrivateState) SetKey(_ context.Context, key string, value []byte) diag.Diagnostics {
	if len(value) == 0 {
		delete(s.values, key)
		return nil
	}
	if !json.Valid(value) {
		return diag.Diagnostics{diag.NewErrorDiagnostic(
			"Invalid credential fingerprint private state",
			fmt.Sprintf("The %q test value must be JSON-encoded.", key),
		)}
	}
	s.values[key] = append([]byte(nil), value...)
	return nil
}

func newRecordingCredentialFingerprintPrivateState() *recordingCredentialFingerprintPrivateState {
	return &recordingCredentialFingerprintPrivateState{values: map[string][]byte{}}
}

func checkCredentialFingerprintRotationState(t *testing.T, privateState credentialFingerprintPrivateState, step string, wantRotation, wantDrift bool) {
	t.Helper()
	ctx := context.Background()

	rotationRequired, diags := RequiresCredentialRotation(ctx, privateState)
	if diags.HasError() {
		t.Fatalf("%s: rotation check returned errors: %v", step, diags)
	}
	if rotationRequired != wantRotation {
		t.Errorf("%s: rotation required = %t, want %t", step, rotationRequired, wantRotation)
	}

	hashDrift, diags := HasCredentialHashDrift(ctx, privateState)
	if diags.HasError() {
		t.Fatalf("%s: drift check returned errors: %v", step, diags)
	}
	if hashDrift != wantDrift {
		t.Errorf("%s: hash drift = %t, want %t", step, hashDrift, wantDrift)
	}
}

func TestCredentialFingerprintInitialObservationRequiresRotation(t *testing.T) {
	ctx := context.Background()
	privateState := newRecordingCredentialFingerprintPrivateState()
	firstHash := "sha256:" + strings.Repeat("a", 64)
	generatedHash := "sha256:" + strings.Repeat("b", 64)

	diags := RecordObservedCredentialHash(ctx, privateState, "", &firstHash, true)
	if diags.HasError() {
		t.Fatalf("initial observation returned errors: %v", diags)
	}
	checkCredentialFingerprintRotationState(t, privateState, "initial observation", true, false)

	// Import and a persisted refresh can supply both public and private hashes on the
	// next read. The matching observation must not cancel the initial rotation.
	diags = RecordObservedCredentialHash(ctx, privateState, firstHash, &firstHash, true)
	if diags.HasError() {
		t.Fatalf("matching observation returned errors: %v", diags)
	}
	checkCredentialFingerprintRotationState(t, privateState, "matching observation", true, false)

	diags = RecordManagedCredentialHash(ctx, privateState, &generatedHash, true)
	if diags.HasError() {
		t.Fatalf("generated hash recording returned errors: %v", diags)
	}
	checkCredentialFingerprintRotationState(t, privateState, "completed rotation", false, false)

	diags = RecordObservedCredentialHash(ctx, privateState, generatedHash, &generatedHash, true)
	if diags.HasError() {
		t.Fatalf("post-rotation observation returned errors: %v", diags)
	}
	checkCredentialFingerprintRotationState(t, privateState, "post-rotation observation", false, false)
}

func TestCredentialFingerprintInitialRotationClearsWithoutGeneratedHash(t *testing.T) {
	ctx := context.Background()
	privateState := newRecordingCredentialFingerprintPrivateState()
	observedHash := "sha256:" + strings.Repeat("c", 64)

	RecordObservedCredentialHash(ctx, privateState, "", &observedHash, true)
	checkCredentialFingerprintRotationState(t, privateState, "initial observation", true, false)

	diags := RecordManagedCredentialHash(ctx, privateState, nil, false)
	if diags.HasError() {
		t.Fatalf("hashless generation returned errors: %v", diags)
	}
	checkCredentialFingerprintRotationState(t, privateState, "hashless generation", false, false)
}

func TestCredentialFingerprintExistingPublicBaseline(t *testing.T) {
	ctx := context.Background()
	privateState := newRecordingCredentialFingerprintPrivateState()
	priorHash := "sha256:" + strings.Repeat("d", 64)
	observedHash := "sha256:" + strings.Repeat("e", 64)

	diags := RecordObservedCredentialHash(ctx, privateState, priorHash, &priorHash, true)
	if diags.HasError() {
		t.Fatalf("matching public baseline returned errors: %v", diags)
	}
	checkCredentialFingerprintRotationState(t, privateState, "matching public baseline", false, false)

	diags = RecordObservedCredentialHash(ctx, privateState, observedHash, &observedHash, true)
	if diags.HasError() {
		t.Fatalf("changed public baseline returned errors: %v", diags)
	}
	checkCredentialFingerprintRotationState(t, privateState, "changed public baseline", true, true)

	// Repeated plans retain the baseline and continue to request replacement.
	diags = RecordObservedCredentialHash(ctx, privateState, observedHash, &observedHash, true)
	if diags.HasError() {
		t.Fatalf("repeated changed observation returned errors: %v", diags)
	}
	checkCredentialFingerprintRotationState(t, privateState, "repeated changed observation", true, true)
}

func TestCredentialFingerprintMissingObservation(t *testing.T) {
	ctx := context.Background()
	privateState := newRecordingCredentialFingerprintPrivateState()

	diags := RecordObservedCredentialHash(ctx, privateState, "", nil, false)
	if diags.HasError() {
		t.Fatalf("missing observation returned errors: %v", diags)
	}
	checkCredentialFingerprintRotationState(t, privateState, "missing observation", false, false)

	checkCredentialFingerprintRotationState(t, nil, "nil private state", false, false)
}
