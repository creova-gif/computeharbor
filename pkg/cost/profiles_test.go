package cost

import (
	"strings"
	"testing"
)

const profilesJSON = `{
	"profiles": [
		{"gpu": "nvidia-a100-80gb", "provider": "aws", "region": "us-east-1",
		 "samples": 5, "recovery_seconds": 4.0, "availability": 0.95,
		 "preemption_rate_h": 0.05, "steps_per_sec": 1.2},
		{"gpu": "nvidia-a100-80gb", "provider": "oci", "region": "us-phoenix-1",
		 "samples": 3, "recovery_seconds": 6.0, "availability": 0.90,
		 "preemption_rate_h": 0.08}
	]
}`

func TestLoadProfiles(t *testing.T) {
	set, err := LoadProfiles(strings.NewReader(profilesJSON))
	if err != nil {
		t.Fatalf("LoadProfiles failed: %v", err)
	}
	if got := len(set.Profiles()); got != 2 {
		t.Fatalf("expected 2 profiles, got %d", got)
	}
	p, ok := set.Lookup(GPUA100_80G, "aws", "us-east-1")
	if !ok {
		t.Fatal("expected profile for a100-80gb/aws/us-east-1")
	}
	if p.RecoverySeconds != 4.0 || p.Samples != 5 {
		t.Fatalf("unexpected profile: %+v", p)
	}
	if _, ok := set.Lookup(GPUA100_80G, "gcp", "us-central1"); ok {
		t.Fatal("unexpected profile match for unprofiled pool")
	}
}

func TestLoadProfilesBareArray(t *testing.T) {
	set, err := LoadProfiles(strings.NewReader(`[{"gpu":"nvidia-l4-24gb","provider":"gcp","region":"us-central1","samples":2,"recovery_seconds":3,"availability":0.9,"preemption_rate_h":0.1}]`))
	if err != nil {
		t.Fatalf("LoadProfiles bare array failed: %v", err)
	}
	if len(set.Profiles()) != 1 {
		t.Fatalf("expected 1 profile, got %d", len(set.Profiles()))
	}
}

func TestLoadProfilesValidation(t *testing.T) {
	cases := []string{
		`{"profiles":[{"gpu":"nvidia-nope","provider":"gcp","region":"x","samples":1}]}`,
		`{"profiles":[{"gpu":"nvidia-l4-24gb","provider":"","region":"x","samples":1}]}`,
		`{"profiles":[{"gpu":"nvidia-l4-24gb","provider":"gcp","region":"x","samples":-1}]}`,
		`{"profiles":[{"gpu":"nvidia-l4-24gb","provider":"gcp","region":"x","samples":1,"availability":1.5}]}`,
		`{"profiles":[{"gpu":"nvidia-l4-24gb","provider":"gcp","region":"x","samples":1,"recovery_seconds":-2}]}`,
		`{"profiles":[{"gpu":"nvidia-l4-24gb","provider":"gcp","region":"x","samples":1},{"gpu":"nvidia-l4-24gb","provider":"gcp","region":"x","samples":2}]}`,
		`not json`,
	}
	for i, doc := range cases {
		if _, err := LoadProfiles(strings.NewReader(doc)); err == nil {
			t.Fatalf("case %d: expected error for %s", i, doc)
		}
	}
}

func TestLookupGPUWeightedMean(t *testing.T) {
	set, err := LoadProfiles(strings.NewReader(profilesJSON))
	if err != nil {
		t.Fatalf("LoadProfiles failed: %v", err)
	}
	rec, prem, ok := set.LookupGPU(GPUA100_80G)
	if !ok {
		t.Fatal("expected LookupGPU match")
	}
	// Weighted: (4.0*5 + 6.0*3) / 8 = 4.75; (0.05*5 + 0.08*3) / 8 = 0.06125
	if rec < 4.74 || rec > 4.76 {
		t.Fatalf("expected recovery ~4.75, got %f", rec)
	}
	if prem < 0.061 || prem > 0.062 {
		t.Fatalf("expected preemption ~0.061, got %f", prem)
	}
	if _, _, ok := set.LookupGPU(GPUH100_80G); ok {
		t.Fatal("unexpected LookupGPU match for unprofiled gpu")
	}
}

func TestRankFleetWithProfiles(t *testing.T) {
	set, err := LoadProfiles(strings.NewReader(profilesJSON))
	if err != nil {
		t.Fatalf("LoadProfiles failed: %v", err)
	}
	base, err := RankFleet(80, "", 0.0)
	if err != nil {
		t.Fatalf("RankFleet failed: %v", err)
	}
	observed, err := RankFleetWithProfiles(80, "", 0.0, set)
	if err != nil {
		t.Fatalf("RankFleetWithProfiles failed: %v", err)
	}
	if len(base) != len(observed) {
		t.Fatalf("placement count changed: %d vs %d", len(base), len(observed))
	}
	// aws/us-east-1 a100-80gb has lower observed recovery (4s vs 12s) and
	// lower preemption rate, so its effective hourly must drop.
	var baseEff, obsEff float64
	for _, p := range base {
		if p.Pool.Provider == "aws" && p.Pool.Region == "us-east-1" && p.Pool.GPU == GPUA100_80G {
			baseEff = p.EffectiveHourlyUSD
		}
	}
	for _, p := range observed {
		if p.Pool.Provider == "aws" && p.Pool.Region == "us-east-1" && p.Pool.GPU == GPUA100_80G {
			obsEff = p.EffectiveHourlyUSD
		}
	}
	if obsEff >= baseEff {
		t.Fatalf("expected observed effective hourly < catalog: %f vs %f", obsEff, baseEff)
	}
}

func TestRankPoolsForWorkloadWithProfiles(t *testing.T) {
	set, err := LoadProfiles(strings.NewReader(profilesJSON))
	if err != nil {
		t.Fatalf("LoadProfiles failed: %v", err)
	}
	base, err := RankPoolsForWorkload(80, 1, 10.0, 0.12)
	if err != nil {
		t.Fatalf("RankPoolsForWorkload failed: %v", err)
	}
	observed, err := RankPoolsForWorkloadWithProfiles(80, 1, 10.0, 0.12, set)
	if err != nil {
		t.Fatalf("RankPoolsForWorkloadWithProfiles failed: %v", err)
	}
	if len(base) == 0 || len(observed) == 0 {
		t.Fatal("expected non-empty rankings")
	}
	// a100-80gb has observed lower recovery + preemption -> lower recovery overhead.
	var baseRes, obsRes EstimateResult
	for _, r := range base {
		if r.Quote.GPU == GPUA100_80G {
			baseRes = r
		}
	}
	for _, r := range observed {
		if r.Quote.GPU == GPUA100_80G {
			obsRes = r
		}
	}
	if obsRes.RecoveryOverheadHrs >= baseRes.RecoveryOverheadHrs {
		t.Fatalf("expected lower recovery overhead with profiles: %f vs %f",
			obsRes.RecoveryOverheadHrs, baseRes.RecoveryOverheadHrs)
	}
}
