package projecttypeenvselectionauthority

// Fork-owned edition data for the head-selection execution RolePolicy. This is the only file a
// renewal edits: it lists the closed registry of editions, names the one new writes use, and holds
// the approved pins of the editions the fork added. v1 stays upstream's and is only listed here.
//
// The approval of edition v2 is recorded by haft decision dec-20261202-a1b5494a: a bound decision
// record, and the approval of the pull request that changes this file by a second account.
//
// To renew: set valid_until on SS.role.001 and TS.role.001 in .haft/specs, add the next edition
// record below with the new section digests (specflow.HashSection of the committed sections), the
// digest of each carrier file as committed, the capture time and the new valid_until, and point
// currentExecutionRolePolicy at it. Keep the older records so stored records still decode.

const (
	executionRolePolicyEditionV2 = "policy-edition:project-typeenv-head-selection-execution-role/v2"

	// currentExecutionRolePolicy is the edition new writes use. Older editions stay in the registry
	// so that stored records decode.
	currentExecutionRolePolicy = executionRolePolicyEditionV2

	executionRoleV2ApprovedBy         = "sashml"
	executionRoleV2BaselineCapturedAt = "2026-12-02T08:37:20Z"
	executionRoleV2ValidUntil         = "2027-03-31T23:59:59Z"

	executionRoleV2SSSectionDigest = "sha256:93e14a747ffd8dbe0e8aff2b86336758c1dc2646b72a5df51a24e5a27f161281"
	executionRoleV2TSSectionDigest = "sha256:789d196869c0daa5815db8c24c2c372c8257d6d249b9204dfde164830a5855b7"
	executionRoleV2SSCarrierDigest = "sha256:ac9281f0941a20ed12d877e03be57c1fe8bd8a8225b2fecec0b3bfec1ecce551"
	executionRoleV2TSCarrierDigest = "sha256:c8de4c1510c5e0010aaa1f38f123fc94b773b006e7d9b7c562e35e9dc581f526"
)

// executionRolePolicyEditionRecords is the closed registry of editions.
func executionRolePolicyEditionRecords() []executionRolePolicyEditionRecord {
	return []executionRolePolicyEditionRecord{
		executionRolePolicyEditionV1Record(),
		executionRolePolicyEditionV2Record(),
	}
}

func executionRolePolicyEditionV2Record() executionRolePolicyEditionRecord {
	return executionRolePolicyEditionRecord{
		edition: executionRolePolicyEditionV2,
		sourcePins: []executionRolePolicySourcePin{
			{
				SectionRef:         executionRoleSSSectionRef,
				SectionDigest:      executionRoleV2SSSectionDigest,
				CarrierRef:         executionRoleSSCarrierRef,
				CarrierDigest:      executionRoleV2SSCarrierDigest,
				Lifecycle:          "active_current_baseline",
				ApprovedBy:         executionRoleV2ApprovedBy,
				BaselineCapturedAt: executionRoleV2BaselineCapturedAt,
				ValidUntil:         executionRoleV2ValidUntil,
			},
			{
				SectionRef:         executionRoleTSSectionRef,
				SectionDigest:      executionRoleV2TSSectionDigest,
				CarrierRef:         executionRoleTSCarrierRef,
				CarrierDigest:      executionRoleV2TSCarrierDigest,
				Lifecycle:          "active_current_baseline",
				ApprovedBy:         executionRoleV2ApprovedBy,
				BaselineCapturedAt: executionRoleV2BaselineCapturedAt,
				ValidUntil:         executionRoleV2ValidUntil,
			},
		},
	}
}
