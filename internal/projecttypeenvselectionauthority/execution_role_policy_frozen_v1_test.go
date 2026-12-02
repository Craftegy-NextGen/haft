package projecttypeenvselectionauthority

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"testing"
)

// Edition v1 is a historical record: stored assignments and permissions carry its digest, and
// DecodeProjectTypeEnvHeadSelectionExecutionRolePolicy accepts only the exact registered bytes.
// Whatever edition becomes current later, these values must not move.
const (
	frozenExecutionRolePolicyV1Digest        = "sha256:85ec4c0e6572579d973bfbebf977a48732dc87bd56a83f74b2fcd2ab21b7b9ed"
	frozenExecutionRolePolicyV1CanonicalHash = "e8f6c4e8cf430f32a966933d960838111b333a88cd0526b23960ef0345ef5b22"
)

func buildFrozenV1(t *testing.T) ProjectTypeEnvHeadSelectionExecutionRolePolicy {
	t.Helper()

	policy, err := projectTypeEnvHeadSelectionExecutionRolePolicyForEdition(
		executionRolePolicyEditionV1,
	)
	if err != nil {
		t.Fatalf("v1 edition does not build: %v", err)
	}
	return policy
}

func TestExecutionRolePolicyV1DigestIsFrozen(t *testing.T) {
	policy := buildFrozenV1(t)

	if got := policy.Digest().String(); got != frozenExecutionRolePolicyV1Digest {
		t.Fatalf("v1 policy digest = %s, want %s", got, frozenExecutionRolePolicyV1Digest)
	}
}

func TestExecutionRolePolicyV1CanonicalBytesAreFrozen(t *testing.T) {
	policy := buildFrozenV1(t)

	sum := sha256.Sum256(policy.CanonicalJSON())
	if got := hex.EncodeToString(sum[:]); got != frozenExecutionRolePolicyV1CanonicalHash {
		t.Fatalf("v1 canonical bytes hash = %s, want %s", got, frozenExecutionRolePolicyV1CanonicalHash)
	}
}

func TestExecutionRolePolicyV1StillDecodesFromItsStoredBytes(t *testing.T) {
	stored := buildFrozenV1(t).CanonicalJSON()

	decoded, err := DecodeProjectTypeEnvHeadSelectionExecutionRolePolicy(stored)
	if err != nil {
		t.Fatalf("stored v1 bytes no longer decode: %v", err)
	}
	if !bytes.Equal(decoded.CanonicalJSON(), stored) {
		t.Fatal("decoded v1 policy does not reproduce its stored bytes")
	}
	if got := decoded.Edition().String(); got != executionRolePolicyEditionV1 {
		t.Fatalf("decoded edition = %q, want %q", got, executionRolePolicyEditionV1)
	}
}
