package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

const defaultControlPlaneURL = "http://127.0.0.1:8080"

func runStatus(args []string, out io.Writer) error {
	fs := flag.NewFlagSet("computeharbor status", flag.ContinueOnError)
	baseURL := fs.String("url", defaultControlPlaneURL, "Control plane base URL")
	orgID := fs.String("org", "", "Organization ID for X-Org-ID header (required)")
	jobID := fs.String("job", "", "Optional job ID to inspect a single job")
	apiKey := fs.String("api-key", os.Getenv("COMPUTEHARBOR_API_KEY"), "Optional Bearer API key for HTTP authentication")
	format := fs.String("format", "json", "Output format: json or table")
	if err := fs.Parse(args); err != nil {
		return err
	}

	org := strings.TrimSpace(*orgID)
	if org == "" {
		return errors.New("-org is required")
	}

	endpoint := strings.TrimRight(*baseURL, "/") + "/v1/jobs"
	if job := strings.TrimSpace(*jobID); job != "" {
		endpoint += "/" + url.PathEscape(job)
	}

	return doGet(&http.Client{Timeout: 10 * time.Second}, endpoint, org, strings.TrimSpace(*apiKey), *format, renderJobsTable, out)
}

func runSavings(args []string, out io.Writer) error {
	fs := flag.NewFlagSet("computeharbor savings", flag.ContinueOnError)
	baseURL := fs.String("url", defaultControlPlaneURL, "Control plane base URL")
	minVRAM := fs.Int("min-vram", 24, "Minimum GPU VRAM in GB")
	provider := fs.String("provider", "", "Optional cloud provider filter")
	minAvail := fs.Float64("min-availability", 0.0, "Minimum fleet availability score")
	apiKey := fs.String("api-key", os.Getenv("COMPUTEHARBOR_API_KEY"), "Optional Bearer API key for HTTP authentication")
	format := fs.String("format", "json", "Output format: json or table")
	if err := fs.Parse(args); err != nil {
		return err
	}

	q := url.Values{}
	q.Set("min_vram", strconv.Itoa(*minVRAM))
	q.Set("min_availability", strconv.FormatFloat(*minAvail, 'f', -1, 64))
	if p := strings.TrimSpace(*provider); p != "" {
		q.Set("provider", p)
	}

	endpoint := strings.TrimRight(*baseURL, "/") + "/v1/fleet/rank?" + q.Encode()
	return doGet(&http.Client{Timeout: 10 * time.Second}, endpoint, "", strings.TrimSpace(*apiKey), *format, renderFleetTable, out)
}

func runBilling(args []string, out io.Writer) error {
	fs := flag.NewFlagSet("computeharbor billing", flag.ContinueOnError)
	baseURL := fs.String("url", defaultControlPlaneURL, "Control plane base URL")
	orgID := fs.String("org", "", "Organization ID for X-Org-ID header (required)")
	fee := fs.Float64("fee", 0.12, "Platform savings fee fraction")
	apiKey := fs.String("api-key", os.Getenv("COMPUTEHARBOR_API_KEY"), "Optional Bearer API key for HTTP authentication")
	format := fs.String("format", "json", "Output format: json or table")
	if err := fs.Parse(args); err != nil {
		return err
	}

	org := strings.TrimSpace(*orgID)
	if org == "" {
		return errors.New("-org is required")
	}

	q := url.Values{}
	q.Set("fee", strconv.FormatFloat(*fee, 'f', -1, 64))

	endpoint := strings.TrimRight(*baseURL, "/") + "/v1/billing/summary?" + q.Encode()
	return doGet(&http.Client{Timeout: 10 * time.Second}, endpoint, org, strings.TrimSpace(*apiKey), *format, renderBillingTable, out)
}

func doGet(client *http.Client, endpoint, orgID, apiKey, format string, renderTable func([]byte, io.Writer) error, out io.Writer) error {
	body, err := doRequest(client, endpoint, orgID, apiKey)
	if err != nil {
		return err
	}
	switch strings.ToLower(strings.TrimSpace(format)) {
	case "", "json":
		return writeIndentedJSON(body, out)
	case "table":
		return renderTable(body, out)
	default:
		return fmt.Errorf("invalid -format %q: want json or table", format)
	}
}

func doRequest(client *http.Client, endpoint, orgID, apiKey string) ([]byte, error) {
	if client == nil {
		client = &http.Client{Timeout: 10 * time.Second}
	}
	req, err := http.NewRequest(http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	if orgID != "" {
		req.Header.Set("X-Org-ID", orgID)
	}
	if apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+apiKey)
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return nil, fmt.Errorf("request failed (%s): %s", resp.Status, strings.TrimSpace(string(body)))
	}
	return body, nil
}

func writeIndentedJSON(body []byte, out io.Writer) error {
	var formatted bytes.Buffer
	if err := json.Indent(&formatted, body, "", "  "); err != nil {
		return fmt.Errorf("invalid JSON response: %w", err)
	}
	formatted.WriteByte('\n')
	_, err := out.Write(formatted.Bytes())
	return err
}

func runInvoice(args []string, out io.Writer) error {
	fs := flag.NewFlagSet("computeharbor invoice", flag.ContinueOnError)
	baseURL := fs.String("url", defaultControlPlaneURL, "Control plane base URL")
	orgID := fs.String("org", "", "Organization ID for X-Org-ID header (required)")
	period := fs.String("period", "", "Optional billing period in YYYY-MM")
	fee := fs.Float64("fee", 0, "Optional fee override (default: deployment contract fee)")
	apiKey := fs.String("api-key", os.Getenv("COMPUTEHARBOR_API_KEY"), "Optional Bearer API key for HTTP authentication")
	format := fs.String("format", "json", "Output format: json or table")
	if err := fs.Parse(args); err != nil {
		return err
	}

	org := strings.TrimSpace(*orgID)
	if org == "" {
		return errors.New("-org is required")
	}

	q := url.Values{}
	if p := strings.TrimSpace(*period); p != "" {
		q.Set("period", p)
	}
	if *fee > 0 {
		q.Set("fee", strconv.FormatFloat(*fee, 'f', -1, 64))
	}

	endpoint := strings.TrimRight(*baseURL, "/") + "/v1/billing/invoice"
	if len(q) > 0 {
		endpoint += "?" + q.Encode()
	}
	return doGet(&http.Client{Timeout: 15 * time.Second}, endpoint, org, strings.TrimSpace(*apiKey), *format, renderInvoiceTable, out)
}

func runExport(args []string, out io.Writer) error {
	fs := flag.NewFlagSet("computeharbor export", flag.ContinueOnError)
	baseURL := fs.String("url", defaultControlPlaneURL, "Control plane base URL")
	orgID := fs.String("org", "", "Organization ID to export (required; must match X-Org-ID)")
	output := fs.String("o", "", "Output file path (default: stdout)")
	apiKey := fs.String("api-key", os.Getenv("COMPUTEHARBOR_API_KEY"), "Optional Bearer API key for HTTP authentication")
	if err := fs.Parse(args); err != nil {
		return err
	}

	org := strings.TrimSpace(*orgID)
	if org == "" {
		return errors.New("-org is required")
	}

	endpoint := strings.TrimRight(*baseURL, "/") + "/v1/orgs/" + url.PathEscape(org) + "/export"
	body, err := doRequest(&http.Client{Timeout: 30 * time.Second}, endpoint, org, strings.TrimSpace(*apiKey))
	if err != nil {
		return err
	}

	if path := strings.TrimSpace(*output); path != "" {
		if err := os.WriteFile(path, append(body, '\n'), 0o600); err != nil {
			return fmt.Errorf("write export: %w", err)
		}
		fmt.Fprintf(out, "exported org %q to %s\n", org, path)
		return nil
	}
	return writeIndentedJSON(body, out)
}
