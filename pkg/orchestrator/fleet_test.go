package orchestrator

import (
	"errors"
	"testing"
	"time"

	"github.com/creova-gif/computeharbor/pkg/cost"
)

func testNode(nodeID, orgID string, gpus ...NodeGPU) WorkerNode {
	return WorkerNode{
		NodeID: nodeID,
		OrgID:  orgID,
		GPUs:   gpus,
	}
}

func TestRegisterAndListNodes(t *testing.T) {
	c := NewCoordinator()

	if _, err := c.RegisterNode(testNode("", "org-a", NodeGPU{GPU: cost.GPUA100_80G, Count: 1})); err == nil {
		t.Fatal("expected error for empty node_id")
	}
	if _, err := c.RegisterNode(testNode("n1", "org-a")); err == nil {
		t.Fatal("expected error for node with no GPUs")
	}
	if _, err := c.RegisterNode(testNode("n1", "org-a", NodeGPU{GPU: "bogus", Count: 1})); err == nil {
		t.Fatal("expected error for unknown GPU")
	}
	if _, err := c.RegisterNode(testNode("n1", "org-a", NodeGPU{GPU: cost.GPUA100_80G, Count: 0})); err == nil {
		t.Fatal("expected error for non-positive count")
	}

	node, err := c.RegisterNode(testNode("n1", "org-a",
		NodeGPU{GPU: cost.GPUA100_80G, VRAMGB: 80, Count: 2},
		NodeGPU{GPU: cost.GPUL4, Count: 1},
	))
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	if node.NodeID != "n1" || len(node.GPUs) != 2 {
		t.Fatalf("unexpected node: %+v", node)
	}

	// Org-scoped listing: org-a sees its own node plus shared nodes.
	if _, err := c.RegisterNode(testNode("shared-1", "", NodeGPU{GPU: cost.GPUH100_80G, Count: 1})); err != nil {
		t.Fatalf("register shared: %v", err)
	}
	if _, err := c.RegisterNode(testNode("n-other", "org-b", NodeGPU{GPU: cost.GPUH100_80G, Count: 1})); err != nil {
		t.Fatalf("register other org: %v", err)
	}

	orgA := c.ListNodes("org-a")
	ids := make([]string, 0, len(orgA))
	for _, n := range orgA {
		ids = append(ids, n.NodeID)
	}
	want := []string{"n1", "shared-1"}
	if len(ids) != len(want) {
		t.Fatalf("org-a nodes = %v, want %v", ids, want)
	}
	for i := range want {
		if ids[i] != want[i] {
			t.Fatalf("org-a nodes = %v, want %v", ids, want)
		}
	}

	// Re-register refreshes inventory.
	if _, err := c.RegisterNode(testNode("n1", "org-a", NodeGPU{GPU: cost.GPUA100_80G, Count: 4})); err != nil {
		t.Fatalf("re-register: %v", err)
	}
	var refreshed NodeView
	for _, n := range c.ListNodes("org-a") {
		if n.NodeID == "n1" {
			refreshed = n
		}
	}
	if refreshed.GPUs[0].Count != 4 || len(refreshed.GPUs) != 1 {
		t.Fatalf("expected refreshed single-GPU inventory, got %+v", refreshed.GPUs)
	}
}

func TestNodeHeartbeatAndDeregister(t *testing.T) {
	c := NewCoordinator()
	if _, err := c.HeartbeatNode("missing"); !errors.Is(err, ErrNodeNotFound) {
		t.Fatalf("expected ErrNodeNotFound, got %v", err)
	}
	if err := c.DeregisterNode("missing"); !errors.Is(err, ErrNodeNotFound) {
		t.Fatalf("expected ErrNodeNotFound, got %v", err)
	}

	if _, err := c.RegisterNode(testNode("n1", "org-a", NodeGPU{GPU: cost.GPUA100_80G, Count: 1})); err != nil {
		t.Fatalf("register: %v", err)
	}
	if _, err := c.HeartbeatNode("n1"); err != nil {
		t.Fatalf("heartbeat: %v", err)
	}
	if err := c.DeregisterNode("n1"); err != nil {
		t.Fatalf("deregister: %v", err)
	}
	if got := len(c.ListNodes("org-a")); got != 0 {
		t.Fatalf("expected 0 nodes after deregister, got %d", got)
	}
}

func TestAutoAssignWorker(t *testing.T) {
	c := NewCoordinator()
	fixed := time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)
	c.WithClock(func() time.Time { return fixed })

	if _, err := c.SubmitJob("job-1", "org-a", cost.GPUA100_80G, 100, 2); err != nil {
		t.Fatalf("submit: %v", err)
	}

	// No nodes -> ErrNoCapacity.
	if _, err := c.AutoAssignWorker("job-1"); !errors.Is(err, ErrNoCapacity) {
		t.Fatalf("expected ErrNoCapacity, got %v", err)
	}

	// Node with wrong SKU only.
	if _, err := c.RegisterNode(testNode("n-wrong", "org-a", NodeGPU{GPU: cost.GPUL4, Count: 4})); err != nil {
		t.Fatalf("register wrong sku: %v", err)
	}
	if _, err := c.AutoAssignWorker("job-1"); !errors.Is(err, ErrNoCapacity) {
		t.Fatalf("expected ErrNoCapacity for SKU mismatch, got %v", err)
	}

	// Matching node, single GPU.
	if _, err := c.RegisterNode(testNode("n-a", "org-a", NodeGPU{GPU: cost.GPUA100_80G, Count: 1})); err != nil {
		t.Fatalf("register n-a: %v", err)
	}
	lease, err := c.AutoAssignWorker("job-1")
	if err != nil {
		t.Fatalf("auto-assign: %v", err)
	}
	if lease.WorkerNodeID != "n-a" || lease.Status != StatusRunning {
		t.Fatalf("unexpected lease: %+v", lease)
	}

	// Capacity exhausted: second job on same org gets no placement while n-a
	// is full but a shared node with capacity exists.
	if _, err := c.SubmitJob("job-2", "org-a", cost.GPUA100_80G, 100, 2); err != nil {
		t.Fatalf("submit job-2: %v", err)
	}
	if _, err := c.RegisterNode(testNode("n-shared", "", NodeGPU{GPU: cost.GPUA100_80G, Count: 1})); err != nil {
		t.Fatalf("register shared: %v", err)
	}
	lease2, err := c.AutoAssignWorker("job-2")
	if err != nil {
		t.Fatalf("auto-assign job-2: %v", err)
	}
	if lease2.WorkerNodeID != "n-shared" {
		t.Fatalf("expected shared node placement, got %q", lease2.WorkerNodeID)
	}

	// Third job: n-a and n-shared both full -> ErrNoCapacity.
	if _, err := c.SubmitJob("job-3", "org-a", cost.GPUA100_80G, 100, 2); err != nil {
		t.Fatalf("submit job-3: %v", err)
	}
	if _, err := c.AutoAssignWorker("job-3"); !errors.Is(err, ErrNoCapacity) {
		t.Fatalf("expected ErrNoCapacity when fleet full, got %v", err)
	}
}

func TestAutoAssignPrefersOrgNodeAndFreeCapacity(t *testing.T) {
	c := NewCoordinator()
	fixed := time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)
	c.WithClock(func() time.Time { return fixed })

	if _, err := c.RegisterNode(testNode("n-shared-big", "", NodeGPU{GPU: cost.GPUA100_80G, Count: 8})); err != nil {
		t.Fatalf("register shared: %v", err)
	}
	if _, err := c.RegisterNode(testNode("n-org", "org-a", NodeGPU{GPU: cost.GPUA100_80G, Count: 1})); err != nil {
		t.Fatalf("register org node: %v", err)
	}
	if _, err := c.SubmitJob("job-1", "org-a", cost.GPUA100_80G, 100, 2); err != nil {
		t.Fatalf("submit: %v", err)
	}

	lease, err := c.AutoAssignWorker("job-1")
	if err != nil {
		t.Fatalf("auto-assign: %v", err)
	}
	// Org-owned node wins over larger shared capacity.
	if lease.WorkerNodeID != "n-org" {
		t.Fatalf("expected org node placement, got %q", lease.WorkerNodeID)
	}
}

func TestAutoAssignPlacementScore(t *testing.T) {
	c := NewCoordinator()
	fixed := time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)
	c.WithClock(func() time.Time { return fixed })

	// Scorer charges by node label suffix: "cheap" beats " pricey ";
	// unlabeled nodes are unscored.
	c.WithPlacementScorer(func(node WorkerNode, _ JobLease) (float64, bool) {
		if node.Labels["pool"] == "cheap" {
			return 1.0, true
		}
		if node.Labels["pool"] == "pricey" {
			return 9.0, true
		}
		return 0, false
	})

	cheap := testNode("n-cheap", "", NodeGPU{GPU: cost.GPUA100_80G, Count: 1})
	cheap.Labels = map[string]string{"pool": "cheap"}
	pricey := testNode("n-pricey", "", NodeGPU{GPU: cost.GPUA100_80G, Count: 4})
	pricey.Labels = map[string]string{"pool": "pricey"}
	unlabeled := testNode("n-unlabeled", "", NodeGPU{GPU: cost.GPUA100_80G, Count: 8})
	for _, n := range []WorkerNode{pricey, unlabeled, cheap} {
		if _, err := c.RegisterNode(n); err != nil {
			t.Fatalf("register %s: %v", n.NodeID, err)
		}
	}
	if _, err := c.SubmitJob("job-1", "org-a", cost.GPUA100_80G, 100, 2); err != nil {
		t.Fatalf("submit: %v", err)
	}

	// Cheapest scored pool wins despite fewer free units; unscored and
	// pricey nodes lose.
	lease, err := c.AutoAssignWorker("job-1")
	if err != nil {
		t.Fatalf("auto-assign: %v", err)
	}
	if lease.WorkerNodeID != "n-cheap" {
		t.Fatalf("expected cheapest scored node, got %q", lease.WorkerNodeID)
	}
}

func TestAutoAssignSkipsStaleNodes(t *testing.T) {
	c := NewCoordinator()
	now := time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)
	c.WithClock(func() time.Time { return now })
	c.WithNodeTTL(30 * time.Second)

	if _, err := c.RegisterNode(testNode("n-stale", "org-a", NodeGPU{GPU: cost.GPUA100_80G, Count: 2})); err != nil {
		t.Fatalf("register: %v", err)
	}
	// Advance clock past node TTL without a node heartbeat.
	now = now.Add(2 * time.Minute)
	if _, err := c.SubmitJob("job-1", "org-a", cost.GPUA100_80G, 100, 2); err != nil {
		t.Fatalf("submit: %v", err)
	}
	if _, err := c.AutoAssignWorker("job-1"); !errors.Is(err, ErrNoCapacity) {
		t.Fatalf("expected ErrNoCapacity for stale node, got %v", err)
	}

	// Node heartbeat refreshes liveness -> placement succeeds.
	if _, err := c.HeartbeatNode("n-stale"); err != nil {
		t.Fatalf("heartbeat: %v", err)
	}
	lease, err := c.AutoAssignWorker("job-1")
	if err != nil {
		t.Fatalf("auto-assign after heartbeat: %v", err)
	}
	if lease.WorkerNodeID != "n-stale" {
		t.Fatalf("expected n-stale placement, got %q", lease.WorkerNodeID)
	}
}

func TestNodeSnapshotRoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := dir + "/state.json"

	c := NewCoordinator()
	if _, err := c.RegisterNode(testNode("n1", "org-a",
		NodeGPU{GPU: cost.GPUA100_80G, Count: 2},
	)); err != nil {
		t.Fatalf("register: %v", err)
	}
	if _, err := c.SubmitJob("job-1", "org-a", cost.GPUA100_80G, 100, 2); err != nil {
		t.Fatalf("submit: %v", err)
	}
	if _, err := c.AutoAssignWorker("job-1"); err != nil {
		t.Fatalf("auto-assign: %v", err)
	}
	if err := c.SaveSnapshot(path); err != nil {
		t.Fatalf("save: %v", err)
	}

	restored, err := LoadCoordinatorFromFile(path)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	nodes := restored.ListNodes("org-a")
	if len(nodes) != 1 || nodes[0].NodeID != "n1" {
		t.Fatalf("expected restored node n1, got %+v", nodes)
	}
	if nodes[0].GPUs[0].Available != 1 {
		t.Fatalf("expected 1 available GPU after restore, got %d", nodes[0].GPUs[0].Available)
	}
	lease, err := restored.GetJob("job-1")
	if err != nil {
		t.Fatalf("get job: %v", err)
	}
	if lease.WorkerNodeID != "n1" || lease.Status != StatusRunning {
		t.Fatalf("expected running job on n1, got %+v", lease)
	}
}
