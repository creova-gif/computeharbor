package cost

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"sort"
)

// MinProfileSamples is the minimum number of benchmark observations before a
// pool profile is trusted over catalog constants.
const MinProfileSamples = 1

var (
	ErrInvalidProfile   = errors.New("invalid pool profile")
	ErrProfileNotFound  = errors.New("pool profile file not found")
	ErrProfileDuplicate = errors.New("duplicate pool profile")
)

// PoolProfile is an observed performance profile for one (gpu, provider,
// region) pool, typically produced by the computeharbor-benchmark harness.
// A profile with empty provider AND region is SKU-scoped: it feeds
// LookupGPU (per-GPU ranking aggregation) but never matches the exact
// per-pool Lookup used by fleet ranking. Values are blended into cost
// ranking in place of catalog constants when Samples >= MinProfileSamples.
type PoolProfile struct {
	GPU             GPUType `json:"gpu"`
	Provider        string  `json:"provider"`
	Region          string  `json:"region"`
	Samples         int     `json:"samples"`
	RecoverySeconds float64 `json:"recovery_seconds"`
	Availability    float64 `json:"availability"`
	PreemptionRateH float64 `json:"preemption_rate_h"`
	StepsPerSec     float64 `json:"steps_per_sec,omitempty"`
}

// ProfilesFile is the on-disk format loaded via -profiles-file. It accepts
// either {"profiles": [...]} or a bare array of PoolProfile.
type ProfilesFile struct {
	Profiles []PoolProfile `json:"profiles"`
}

// ProfileSet indexes pool profiles for lookup during ranking.
type ProfileSet struct {
	profiles []PoolProfile
	byKey    map[string]PoolProfile
}

func profileKey(gpu GPUType, provider, region string) string {
	return string(gpu) + "|" + provider + "|" + region
}

// LoadProfilesFile reads and validates a profiles JSON file from disk.
func LoadProfilesFile(path string) (*ProfileSet, error) {
	f, err := os.Open(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("%w: %s", ErrProfileNotFound, path)
		}
		return nil, err
	}
	defer f.Close()
	return LoadProfiles(f)
}

// LoadProfiles parses a profiles document from r.
func LoadProfiles(r io.Reader) (*ProfileSet, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	var file ProfilesFile
	if err := json.Unmarshal(data, &file); err != nil || file.Profiles == nil {
		var bare []PoolProfile
		if err2 := json.Unmarshal(data, &bare); err2 != nil {
			return nil, fmt.Errorf("%w: expected {\"profiles\": [...]} or a JSON array", ErrInvalidProfile)
		}
		file.Profiles = bare
	}
	set := &ProfileSet{byKey: make(map[string]PoolProfile, len(file.Profiles))}
	for _, p := range file.Profiles {
		if err := validateProfile(p); err != nil {
			return nil, err
		}
		key := profileKey(p.GPU, p.Provider, p.Region)
		if _, dup := set.byKey[key]; dup {
			return nil, fmt.Errorf("%w: %s", ErrProfileDuplicate, key)
		}
		set.profiles = append(set.profiles, p)
		set.byKey[key] = p
	}
	sort.Slice(set.profiles, func(i, j int) bool {
		return profileKey(set.profiles[i].GPU, set.profiles[i].Provider, set.profiles[i].Region) <
			profileKey(set.profiles[j].GPU, set.profiles[j].Provider, set.profiles[j].Region)
	})
	return set, nil
}

func validateProfile(p PoolProfile) error {
	if _, ok := defaultCatalog[p.GPU]; !ok {
		return fmt.Errorf("%w: unknown gpu %q", ErrInvalidProfile, p.GPU)
	}
	if (p.Provider == "") != (p.Region == "") {
		return fmt.Errorf("%w: provider and region must both be set or both be empty", ErrInvalidProfile)
	}
	if p.Samples < 0 {
		return fmt.Errorf("%w: samples cannot be negative", ErrInvalidProfile)
	}
	for name, v := range map[string]float64{
		"recovery_seconds":  p.RecoverySeconds,
		"availability":      p.Availability,
		"preemption_rate_h": p.PreemptionRateH,
		"steps_per_sec":     p.StepsPerSec,
	} {
		if math.IsNaN(v) || math.IsInf(v, 0) || v < 0 {
			return fmt.Errorf("%w: %s must be a non-negative finite number", ErrInvalidProfile, name)
		}
	}
	if p.Availability > 1 {
		return fmt.Errorf("%w: availability must be <= 1", ErrInvalidProfile)
	}
	return nil
}

// Lookup returns the profile for an exact (gpu, provider, region) pool.
func (s *ProfileSet) Lookup(gpu GPUType, provider, region string) (PoolProfile, bool) {
	if s == nil {
		return PoolProfile{}, false
	}
	p, ok := s.byKey[profileKey(gpu, provider, region)]
	return p, ok
}

// LookupGPU aggregates all profiles for a GPU SKU across pools, returning
// sample-weighted means for ranking math that operates per-GPU.
func (s *ProfileSet) LookupGPU(gpu GPUType) (recoverySeconds, preemptionRateH float64, ok bool) {
	if s == nil {
		return 0, 0, false
	}
	var wsum, recSum, premSum float64
	var n int
	for _, p := range s.profiles {
		if p.GPU != gpu || p.Samples < MinProfileSamples {
			continue
		}
		w := float64(p.Samples)
		wsum += w
		recSum += p.RecoverySeconds * w
		premSum += p.PreemptionRateH * w
		n++
	}
	if n == 0 || wsum == 0 {
		return 0, 0, false
	}
	return recSum / wsum, premSum / wsum, true
}

// Profiles returns a copy of the loaded profiles for inspection.
func (s *ProfileSet) Profiles() []PoolProfile {
	if s == nil {
		return nil
	}
	out := make([]PoolProfile, len(s.profiles))
	copy(out, s.profiles)
	return out
}
