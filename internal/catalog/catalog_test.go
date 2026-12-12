package catalog

import "testing"

func TestIdentifyKnownModelsAndConflicts(t *testing.T) {
	// Exact U6M match (QCA_MAPLE, 0xa651)
	res := Identify("U6M", 0xa651)
	if res.Status != "exact" || res.Conflict || res.Profile == nil {
		t.Fatalf("expected exact U6M match, got %+v", res)
	}
	if res.Profile.Chipset != "QCA_MAPLE" || !res.Profile.ProvisionSupported {
		t.Fatalf("unexpected U6M profile: %+v", res.Profile)
	}

	// UAM6 (MediaTek U6-Mesh EA, 0xa611) must NOT be allowlisted for U6M QCA provisioning.
	if ok, _ := SupportsProvisioning("UAM6", 0xa611); ok {
		t.Fatal("UAM6 (MediaTek) must not be allowlisted for U6M provisioning")
	}

	// Marketing SKU alone ("U6-Mesh") is ambiguous between UAM6 and U6M and must not match.
	if ok, _ := SupportsProvisioning("U6-Mesh", 0); ok {
		t.Fatal("ambiguous SKU U6-Mesh must not be allowlisted without model code/sysid")
	}

	// Conflict detection: USMINI with USMINI2 sysid (0xed31)
	conf := Identify("USMINI", 0xed31)
	if !conf.Conflict || conf.Status != "conflict" {
		t.Fatalf("expected conflict for USMINI + 0xed31, got %+v", conf)
	}
	if ok, _ := SupportsProvisioning("USMINI", 0xed31); ok {
		t.Fatal("conflicting identity must never be allowlisted")
	}

	// Switch USMINI2 (0xed31) is recognized as a switch but remains observation-only for now.
	if ok, _ := SupportsProvisioning("USMINI2", 0xed31); ok {
		t.Fatal("expected USMINI2 switch to remain observation-only")
	}
	if !IsSwitch("USMINI2", 0xed31) {
		t.Fatal("expected IsSwitch(USMINI2, 0xed31) == true")
	}

	// Power-only USP-PDU-Pro (0xed12) must be excluded from switch provisioning.
	if ok, _ := SupportsProvisioning("USPPDUP", 0xed12); ok {
		t.Fatal("power-only device USPPDUP must not be allowlisted for switch provisioning")
	}
	if IsSwitch("USPPDUP", 0xed12) {
		t.Fatal("power-only device must not be treated as a switch")
	}

	// Decimal and hex ParseSysID
	if got := ParseSysID(42577); got != 0xa651 {
		t.Fatalf("ParseSysID(42577) = 0x%x, want 0xa651", got)
	}
	if got := ParseSysID("0xa651"); got != 0xa651 {
		t.Fatalf("ParseSysID(\"0xa651\") = 0x%x, want 0xa651", got)
	}
}
