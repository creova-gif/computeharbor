package orchestrator

import (
	"errors"
	"fmt"
	"sort"
	"time"

	"github.com/creova-gif/computeharbor/pkg/cost"
	"github.com/creova-gif/computeharbor/pkg/events"
)

// NodeGPU describes a GPU SKU and unit count advertised by a worker node.
type NodeGPU struct {
	GPU    cost.GPUType `json:"gpu"`
	VRAMGB int          `json:"vram_gb,omitempty"`
	Count  int          `json:"count"`
}

// WorkerNode is a registered compute node in the fleet. Nodes with an empty
// OrgID are shared fleet capacity; otherwise they belong to that org.
type WorkerNode struct {
	NodeID       string            `json:"node_id"`
	OrgID        string            `json:"org_id,omitempty"`
	GPUs         []NodeGPU         `json:"gpus"`
	Labels       map[string]string `json:"labels,omitempty"`
	RegisteredAt time.Time         `json:"registered_at"`
	LastSeenAt   time.Time         `json:"last_seen_at"`
}

// NodeGPUAvailability is a node's advertised capacity minus jobs currently
// occupying it, per GPU SKU.
type NodeGPUAvailability struct {
	NodeGPU
	Available int `json:"available"`
}

// NodeView is a WorkerNode enriched with live availability for API responses.
type NodeView struct {
	WorkerNode
	GPUs       []NodeGPUAvailability `json:"gpus"`
	ActiveJobs int                   `json:"active_jobs"`
	Stale      bool                  `json:"stale"`
}

var (
	ErrNodeNotFound = errors.New("node not found")
	ErrNoCapacity   = errors.New("no registered node has capacity for job")
)

// activeStatuses are lease states that occupy node capacity.
var activeStatuses = map[JobStatus]bool{
	StatusRunning:       true,
	StatusCheckpointing: true,
	StatusMigrating:     true,
}

// nodeActiveJobs counts leases in active states pinned to nodeID.
func (c *Coordinator) nodeActiveJobs(nodeID string) int {
	n := 0
	for _, job := range c.jobs {
		if job.WorkerNodeID == nodeID && activeStatuses[job.Status] {
			n++
		}
	}
	return n
}

// nodeGPUFree returns advertised units of gpuSKU on node minus active jobs on
// that node requiring the same SKU. Caller must hold c.mu.
func (c *Coordinator) nodeGPUFree(node *WorkerNode, sku cost.GPUType) int {
	free := 0
	advertised := false
	for _, g := range node.GPUs {
		if g.GPU == sku {
			free += g.Count
			advertised = true
		}
	}
	if !advertised {
		return 0
	}
	used := 0
	for _, job := range c.jobs {
		if job.WorkerNodeID == node.NodeID && job.GPU == sku && activeStatuses[job.Status] {
			used++
		}
	}
	return free - used
}

// RegisterNode upserts a worker node's advertised GPU inventory. Re-registering
// an existing node_id refreshes GPUs, labels, org, and timestamps.
func (c *Coordinator) RegisterNode(node WorkerNode) (WorkerNode, error) {
	if node.NodeID == "" {
		return WorkerNode{}, fmt.Errorf("%w: node_id is required", ErrInvalidTransition)
	}
	if len(node.GPUs) == 0 {
		return WorkerNode{}, fmt.Errorf("%w: node must advertise at least one gpu", ErrInvalidTransition)
	}
	seen := make(map[cost.GPUType]bool, len(node.GPUs))
	for i := range node.GPUs {
		g := &node.GPUs[i]
		if _, err := cost.LookupQuote(g.GPU); err != nil {
			return WorkerNode{}, err
		}
		if g.Count <= 0 {
			return WorkerNode{}, fmt.Errorf("%w: gpu %s count must be positive", ErrInvalidTransition, g.GPU)
		}
		if seen[g.GPU] {
			return WorkerNode{}, fmt.Errorf("%w: duplicate gpu %s", ErrInvalidTransition, g.GPU)
		}
		seen[g.GPU] = true
		g.VRAMGB = max(g.VRAMGB, 0)
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	now := c.now().UTC()
	existing, ok := c.nodes[node.NodeID]
	if !ok {
		existing = &WorkerNode{NodeID: node.NodeID, RegisteredAt: now}
		c.nodes[node.NodeID] = existing
	}
	existing.OrgID = node.OrgID
	existing.GPUs = node.GPUs
	existing.Labels = node.Labels
	existing.LastSeenAt = now
	return cloneNode(existing), nil
}

// HeartbeatNode refreshes a registered node's LastSeenAt.
func (c *Coordinator) HeartbeatNode(nodeID string) (WorkerNode, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	node, ok := c.nodes[nodeID]
	if !ok {
		return WorkerNode{}, fmt.Errorf("%w: %s", ErrNodeNotFound, nodeID)
	}
	node.LastSeenAt = c.now().UTC()
	return cloneNode(node), nil
}

// DeregisterNode removes a node from the fleet registry.
func (c *Coordinator) DeregisterNode(nodeID string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, ok := c.nodes[nodeID]; !ok {
		return fmt.Errorf("%w: %s", ErrNodeNotFound, nodeID)
	}
	delete(c.nodes, nodeID)
	return nil
}

// NodePool returns the provider/region labels advertised by a registered
// node, used to attribute job history to a cost-catalog pool. Empty strings
// mean the node is unknown or unlabeled.
func (c *Coordinator) NodePool(nodeID string) (provider, region string) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	node, ok := c.nodes[nodeID]
	if !ok {
		return "", ""
	}
	return node.Labels["provider"], node.Labels["region"]
}

// ListNodes returns registered nodes visible to orgID (own org plus shared
// fleet nodes), sorted by node_id, enriched with live GPU availability.
func (c *Coordinator) ListNodes(orgID string) []NodeView {
	c.mu.RLock()
	defer c.mu.RUnlock()

	out := make([]NodeView, 0, len(c.nodes))
	for _, node := range c.nodes {
		if node.OrgID != "" && node.OrgID != orgID {
			continue
		}
		staleBefore := c.now().Add(-c.nodeTTL)
		view := NodeView{
			WorkerNode: cloneNode(node),
			ActiveJobs: c.nodeActiveJobs(node.NodeID),
			Stale:      node.LastSeenAt.Before(staleBefore),
		}
		view.GPUs = make([]NodeGPUAvailability, 0, len(node.GPUs))
		for _, g := range node.GPUs {
			view.GPUs = append(view.GPUs, NodeGPUAvailability{
				NodeGPU:   g,
				Available: c.nodeGPUFree(node, g.GPU),
			})
		}
		out = append(out, view)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].NodeID < out[j].NodeID })
	return out
}

// PlacementScore rates a candidate node for a job; lower scores win.
// ok=false means the node has no cost model (unlabeled or uncatalogued
// pool) and falls back to the capacity heuristic ordering.
type PlacementScore func(node WorkerNode, job JobLease) (score float64, ok bool)

// AutoAssignWorker schedules jobID onto the best registered node with free
// capacity for the job's GPU SKU, then performs the standard assign
// transition. Candidates must have been seen within nodeTTL. Selection
// prefers org-owned nodes; within each ownership group, nodes with a
// placement score rank by ascending cost (cheapest expected pool first),
// then unscored nodes by most free units (bin-packing), then lowest
// node_id for determinism.
func (c *Coordinator) AutoAssignWorker(jobID string) (JobLease, error) {
	var sink events.Sink
	var evt *events.Event
	defer func() {
		if sink != nil && evt != nil {
			sink.Emit(*evt)
		}
	}()

	c.mu.Lock()
	defer c.mu.Unlock()

	job, ok := c.jobs[jobID]
	if !ok {
		return JobLease{}, fmt.Errorf("%w: %s", ErrJobNotFound, jobID)
	}
	if job.Status != StatusQueued && job.Status != StatusMigrating {
		return JobLease{}, fmt.Errorf("%w: cannot assign worker in state %s", ErrInvalidTransition, job.Status)
	}

	cutoff := c.now().Add(-c.nodeTTL)
	type candidate struct {
		node    *WorkerNode
		free    int
		orgMine bool
		score   float64
		scored  bool
	}
	var candidates []candidate
	for _, node := range c.nodes {
		if node.LastSeenAt.Before(cutoff) {
			continue
		}
		if node.OrgID != "" && node.OrgID != job.OrgID {
			continue
		}
		free := c.nodeGPUFree(node, job.GPU)
		if free > 0 {
			cand := candidate{
				node:    node,
				free:    free,
				orgMine: node.OrgID == job.OrgID,
			}
			if c.placement != nil {
				if score, ok := c.placement(cloneNode(node), *job); ok {
					cand.score = score
					cand.scored = true
				}
			}
			candidates = append(candidates, cand)
		}
	}
	if len(candidates) == 0 {
		return JobLease{}, fmt.Errorf("%w: %s", ErrNoCapacity, jobID)
	}
	sort.Slice(candidates, func(i, j int) bool {
		if candidates[i].orgMine != candidates[j].orgMine {
			return candidates[i].orgMine
		}
		if candidates[i].scored != candidates[j].scored {
			return candidates[i].scored
		}
		if candidates[i].scored && candidates[i].score != candidates[j].score {
			return candidates[i].score < candidates[j].score
		}
		if candidates[i].free != candidates[j].free {
			return candidates[i].free > candidates[j].free
		}
		return candidates[i].node.NodeID < candidates[j].node.NodeID
	})
	cloned, err := c.assignWorkerLocked(job, candidates[0].node.NodeID)
	if err != nil {
		return JobLease{}, err
	}
	if c.sink != nil {
		sink = c.sink
		e := c.newEvent(events.EventJobAssigned, cloned)
		evt = &e
	}
	return cloned, nil
}

// assignWorkerLocked performs the assign state transition. Caller must hold
// c.mu and pass a job already validated for assignment.
func (c *Coordinator) assignWorkerLocked(job *JobLease, workerNodeID string) (JobLease, error) {
	now := c.now()
	if job.Status == StatusMigrating && !job.PreemptedAt.IsZero() {
		job.LastRecoveryDurMs = now.Sub(job.PreemptedAt).Milliseconds()
	}
	if job.Telemetry != nil {
		job.ObservedActiveSec += job.Telemetry.TrainElapsedSec
		job.Telemetry = nil
	}
	job.WorkerNodeID = workerNodeID
	job.Status = StatusRunning
	job.LastHeartbeatAt = now
	job.UpdatedAt = now
	cloned := cloneLease(job)
	return cloned, nil
}

func cloneNode(n *WorkerNode) WorkerNode {
	out := *n
	if n.GPUs != nil {
		out.GPUs = append([]NodeGPU(nil), n.GPUs...)
	}
	if n.Labels != nil {
		out.Labels = make(map[string]string, len(n.Labels))
		for k, v := range n.Labels {
			out.Labels[k] = v
		}
	}
	return out
}
