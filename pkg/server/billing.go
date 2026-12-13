package server

import (
	"net/http"
	"strings"
	"time"
)

const defaultBillingFeeFraction = 0.12

func (s *Server) handleBillingSummary(w http.ResponseWriter, r *http.Request) {
	orgID := strings.TrimSpace(r.Header.Get("X-Org-ID"))
	if orgID == "" {
		writeError(w, http.StatusForbidden, "X-Org-ID header is required")
		return
	}

	fee, err := s.feeOrDefault(orgID, r.URL.Query().Get("fee"))
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	summary, err := s.coord.BillingSummary(orgID, fee)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, summary)
}

func (s *Server) handleBillingInvoice(w http.ResponseWriter, r *http.Request) {
	orgID := strings.TrimSpace(r.Header.Get("X-Org-ID"))
	if orgID == "" {
		writeError(w, http.StatusForbidden, "X-Org-ID header is required")
		return
	}

	q := r.URL.Query()
	if period := q.Get("period"); period != "" {
		if _, err := time.Parse("2006-01", period); err != nil {
			writeError(w, http.StatusBadRequest, "period must be YYYY-MM")
			return
		}
	}
	fee, err := s.feeOrDefault(orgID, q.Get("fee"))
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	invoice, err := s.coord.BillingInvoiceForOrg(orgID, fee, q.Get("period"))
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, invoice)
}
