package catalog

import (
	"fmt"
	"strconv"
	"strings"
)

// HardwareProfile describes a compiled UniFi device model from the offline catalog.
type HardwareProfile struct {
	Model              string
	Family             string // uap, usw, ugw, etc.
	Chipset            string
	SysID              uint32
	Ports              int
	SKU                string
	Product            string
	Radios             []string
	PowerOnly          bool
	ProvisionSupported bool
}

type IdentityResult struct {
	Profile  *HardwareProfile
	Status   string // exact, matched, conflict, unknown
	Conflict bool
	Reason   string
}

var (
	byModel map[string]*HardwareProfile
	bySysID map[uint32][]*HardwareProfile
)

func init() {
	byModel = make(map[string]*HardwareProfile, len(compiledProfiles))
	bySysID = make(map[uint32][]*HardwareProfile, len(compiledProfiles))
	for i := range compiledProfiles {
		p := &compiledProfiles[i]
		byModel[strings.ToUpper(p.Model)] = p
		if p.SysID != 0 {
			bySysID[p.SysID] = append(bySysID[p.SysID], p)
		}
	}
}

func FormatSysID(id uint32) string {
	if id == 0 {
		return ""
	}
	return fmt.Sprintf("0x%04x", id)
}

// ParseSysID parses a numeric Inform sysid (float64/int/uint32) or hex/decimal string ("0xa651" or "42577").
func ParseSysID(v any) uint32 {
	switch x := v.(type) {
	case uint32:
		return x
	case int:
		if x > 0 {
			return uint32(x)
		}
	case int64:
		if x > 0 {
			return uint32(x)
		}
	case float64:
		if x > 0 {
			return uint32(x)
		}
	case string:
		s := strings.TrimSpace(strings.ToLower(x))
		if s == "" {
			return 0
		}
		if strings.HasPrefix(s, "0x") {
			if n, err := strconv.ParseUint(s[2:], 16, 32); err == nil {
				return uint32(n)
			}
			return 0
		}
		if n, err := strconv.ParseUint(s, 10, 32); err == nil {
			return uint32(n)
		}
		if n, err := strconv.ParseUint(s, 16, 32); err == nil {
			return uint32(n)
		}
	}
	return 0
}

// LookupByModel returns the compiled profile for an exact case-insensitive model code.
func LookupByModel(model string) *HardwareProfile {
	return byModel[strings.ToUpper(strings.TrimSpace(model))]
}

// LookupBySysID returns compiled profiles matching a numeric system ID.
func LookupBySysID(sysID uint32) []*HardwareProfile {
	return bySysID[sysID]
}

// Identify resolves a device from its reported model code and numeric sysid.
// If both are present and disagree, it flags a conflict so provisioning is refused.
func Identify(model string, sysID uint32) IdentityResult {
	m := strings.ToUpper(strings.TrimSpace(model))
	mp := byModel[m]
	sps := bySysID[sysID]

	if m != "" && sysID != 0 {
		if mp != nil {
			if mp.SysID == sysID {
				return IdentityResult{Profile: mp, Status: "exact"}
			}
			return IdentityResult{
				Profile:  mp,
				Status:   "conflict",
				Conflict: true,
				Reason:   fmt.Sprintf("model %s expects sysid %s, got %s", mp.Model, FormatSysID(mp.SysID), FormatSysID(sysID)),
			}
		}
		if len(sps) == 1 {
			return IdentityResult{
				Profile:  sps[0],
				Status:   "conflict",
				Conflict: true,
				Reason:   fmt.Sprintf("unknown model %q conflicts with sysid %s (%s)", model, FormatSysID(sysID), sps[0].Model),
			}
		}
		return IdentityResult{Status: "unknown", Reason: fmt.Sprintf("unrecognized model %q / sysid %s", model, FormatSysID(sysID))}
	}

	if sysID != 0 {
		if len(sps) == 1 {
			return IdentityResult{Profile: sps[0], Status: "matched"}
		}
		if len(sps) > 1 {
			return IdentityResult{Status: "unknown", Reason: fmt.Sprintf("ambiguous sysid %s", FormatSysID(sysID))}
		}
	}
	if mp != nil {
		return IdentityResult{Profile: mp, Status: "matched"}
	}
	return IdentityResult{Status: "unknown"}
}

// SupportsProvisioning reports whether the (model, sysID) pair is explicitly
// allowlisted for management/provisioning (U6M AP and non-power-only USW switches).
// An empty (model, sysID) pair is allowed only for pre-registration previews.
func SupportsProvisioning(model string, sysID uint32) (bool, string) {
	m := strings.TrimSpace(model)
	if m == "" && sysID == 0 {
		return true, ""
	}
	res := Identify(m, sysID)
	if res.Conflict {
		return false, "identity conflict: " + res.Reason
	}
	if res.Profile == nil {
		return false, fmt.Sprintf("unsupported or unknown hardware (model=%q, sysid=%s)", model, FormatSysID(sysID))
	}
	if res.Profile.PowerOnly {
		return false, fmt.Sprintf("power-only device %s is excluded from switch provisioning", res.Profile.Model)
	}
	if !res.Profile.ProvisionSupported {
		return false, fmt.Sprintf("model %s (%s, %s) is monitoring-only; provisioning is not enabled for this profile", res.Profile.Model, res.Profile.Family, res.Profile.Chipset)
	}
	return true, ""
}

// IsSwitch reports whether the (model, sysID) resolves to a real non-power-only UniFi switch.
func IsSwitch(model string, sysID uint32) bool {
	res := Identify(model, sysID)
	return !res.Conflict && res.Profile != nil && res.Profile.Family == "usw" && !res.Profile.PowerOnly
}
