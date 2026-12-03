package server

import (
	"net/http"
	"strings"

	"github.com/creova-gif/computeharbor/pkg/orchestrator"
)

type registerNodeRequest struct {
	NodeID string                 `json:"node_id"`
	OrgID  string                 `json:"org_id,omitempty"`
	GPUs   []orchestrator.NodeGPU `json:"gpus"`
	Labels map[string]string      `json:"labels,omitempty"`
}

// handleRegisterNode upserts a worker node's advertised GPU inventory.
// Re-registering the same node_id refreshes capacity and timestamps.
func (s *Server) handleRegisterNode(w http.ResponseWriter, r *http.Request) {
	var req registerNodeRequest
	if err := decodeJSONBody(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if strings.TrimSpace(req.NodeID) == "" {
		writeError(w, http.StatusBadRequest, "node_id is required")
		return
	}

	node, err := s.coord.RegisterNode(orchestrator.WorkerNode{
		NodeID: req.NodeID,
		OrgID:  strings.TrimSpace(req.OrgID),
		GPUs:   req.GPUs,
		Labels: req.Labels,
	})
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, node)
}

// handleListNodes returns fleet nodes visible to the requesting org (own org
// plus shared nodes) with live GPU availability.
func (s *Server) handleListNodes(w http.ResponseWriter, r *http.Request) {
	orgID := strings.TrimSpace(r.Header.Get("X-Org-ID"))
	if orgID == "" {
		writeError(w, http.StatusForbidden, "X-Org-ID header is required")
		return
	}
	writeJSON(w, http.StatusOK, s.coord.ListNodes(orgID))
}

// nodeVisibleToOrg reports whether nodeID is registered and visible to orgID
// (own org or shared fleet node).
func (s *Server) nodeVisibleToOrg(orgID, nodeID string) bool {
	for _, n := range s.coord.ListNodes(orgID) {
		if n.NodeID == nodeID {
			return true
		}
	}
	return false
}

// handleNodeHeartbeat refreshes a node's LastSeenAt so auto-assignment keeps
// considering it. Shared nodes (empty org_id) accept heartbeats from any org.
func (s *Server) handleNodeHeartbeat(w http.ResponseWriter, r *http.Request) {
	nodeID := r.PathValue("id")
	orgID := strings.TrimSpace(r.Header.Get("X-Org-ID"))
	if orgID == "" {
		writeError(w, http.StatusForbidden, "X-Org-ID header is required")
		return
	}
	if !s.nodeVisibleToOrg(orgID, nodeID) {
		writeError(w, http.StatusNotFound, "node not found")
		return
	}

	node, err := s.coord.HeartbeatNode(nodeID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, node)
}

// handleDeregisterNode removes a node from the fleet registry.
func (s *Server) handleDeregisterNode(w http.ResponseWriter, r *http.Request) {
	nodeID := r.PathValue("id")
	orgID := strings.TrimSpace(r.Header.Get("X-Org-ID"))
	if orgID == "" {
		writeError(w, http.StatusForbidden, "X-Org-ID header is required")
		return
	}
	if !s.nodeVisibleToOrg(orgID, nodeID) {
		writeError(w, http.StatusNotFound, "node not found")
		return
	}
	if err := s.coord.DeregisterNode(nodeID); err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "deregistered", "node_id": nodeID})
}
