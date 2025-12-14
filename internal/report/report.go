package report

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

func FromSSLLabsFullJSON(raw []byte) (*Report, error) {
	var a analyzeFull
	if err := json.Unmarshal(raw, &a); err != nil {
		return nil, fmt.Errorf("unmarshal full json: %w", err)
	}

	r := &Report{
		Host:            a.Host,
		Status:          a.Status,
		StatusMessage:   a.StatusMessage,
		EngineVersion:   a.EngineVersion,
		CriteriaVersion: a.CriteriaVersion,
		StartTimeMs:     a.StartTime,
		TestTimeMs:      a.TestTime,
	}

	for _, ep := range a.Endpoints {
		er := EndpointReport{
			IPAddress:     ep.IPAddress,
			ServerName:    ep.ServerName,
			StatusMessage: ep.StatusMessage,
			Grade:         ep.Grade,
			HasWarnings:   ep.HasWarnings,
			DurationMs:    ep.Duration,
		}

		for _, p := range ep.Details.Protocols {
			er.Protocols = append(er.Protocols, Protocol{
				Name:    p.Name,
				Version: p.Version,
			})
		}

		if ep.Details.HstsPolicy.Status != "" {
			er.HSTS = ep.Details.HstsPolicy.Status
		}

		// Cert summary (si existe)
		if ep.Details.Cert.Subject != "" || ep.Details.Cert.IssuerSubject != "" {
			er.Cert = &CertificateSummary{
				Subject:       ep.Details.Cert.Subject,
				IssuerSubject: ep.Details.Cert.IssuerSubject,
				NotBeforeMs:   ep.Details.Cert.NotBefore,
				NotAfterMs:    ep.Details.Cert.NotAfter,
				KeyAlg:        ep.Details.Cert.KeyAlg,
				KeySize:       ep.Details.Cert.KeySize,
				SigAlg:        ep.Details.Cert.SigAlg,
			}
		}

		r.Endpoints = append(r.Endpoints, er)
	}

	return r, nil
}

func (r *Report) String() string {
	var b strings.Builder

	fmt.Fprintf(&b, "\n==================== SSL LABS REPORT (SUMMARY) ====================\n")
	fmt.Fprintf(&b, "Host: %s\n", r.Host)
	fmt.Fprintf(&b, "Status: %s", r.Status)
	if r.StatusMessage != "" {
		fmt.Fprintf(&b, " (%s)", r.StatusMessage)
	}
	fmt.Fprintln(&b)

	if r.EngineVersion != "" || r.CriteriaVersion != "" {
		fmt.Fprintf(&b, "Engine: %s | Criteria: %s\n", r.EngineVersion, r.CriteriaVersion)
	}

	if r.StartTimeMs > 0 {
		fmt.Fprintf(&b, "Start: %s\n", formatMs(r.StartTimeMs))
	}
	if r.TestTimeMs > 0 {
		fmt.Fprintf(&b, "Test:  %s\n", formatMs(r.TestTimeMs))
	}

	fmt.Fprintf(&b, "\nEndpoints (%d):\n", len(r.Endpoints))
	for i, ep := range r.Endpoints {
		fmt.Fprintf(&b, "  [%d] IP: %s \n", i+1, ep.IPAddress)
		if ep.ServerName != "" {
			fmt.Fprintf(&b, "      Server: %s\n", ep.ServerName)
		}
		if ep.Grade != "" {
			fmt.Fprintf(&b, "      Grade: %s\n", ep.Grade)
		}
		fmt.Fprintf(&b, "      Warnings: %v\n", ep.HasWarnings)
		if ep.StatusMessage != "" {
			fmt.Fprintf(&b, "      Status: %s\n", ep.StatusMessage)
		}
		if ep.DurationMs > 0 {
			fmt.Fprintf(&b, "      Duration: %s\n", time.Duration(ep.DurationMs)*time.Millisecond)
		}

		if len(ep.Protocols) > 0 {
			fmt.Fprintf(&b, "      Protocols: %s\n", joinProtocols(ep.Protocols))
		}

		if ep.HSTS != "" {
			fmt.Fprintf(&b, "      HSTS: %s\n", ep.HSTS)
		}

		if ep.Cert != nil {
			fmt.Fprintf(&b, "      Cert Subject: %s\n", ep.Cert.Subject)
			if ep.Cert.IssuerSubject != "" {
				fmt.Fprintf(&b, "      Cert Issuer:  %s\n", ep.Cert.IssuerSubject)
			}
			if ep.Cert.NotBeforeMs > 0 && ep.Cert.NotAfterMs > 0 {
				fmt.Fprintf(&b, "      Cert Valid:   %s  ->  %s\n",
					formatMs(ep.Cert.NotBeforeMs), formatMs(ep.Cert.NotAfterMs))
			}
			if ep.Cert.KeyAlg != "" && ep.Cert.KeySize > 0 {
				fmt.Fprintf(&b, "      Cert Key:     %s %d\n", ep.Cert.KeyAlg, ep.Cert.KeySize)
			}
			if ep.Cert.SigAlg != "" {
				fmt.Fprintf(&b, "      Cert SigAlg:  %s\n", ep.Cert.SigAlg)
			}
		}

		fmt.Fprintln(&b)
	}

	return b.String()
}

func joinProtocols(ps []Protocol) string {
	parts := make([]string, 0, len(ps))
	for _, p := range ps {
		if p.Name == "" && p.Version == "" {
			continue
		}
		if p.Name != "" && p.Version != "" {
			parts = append(parts, p.Name+" "+p.Version)
			continue
		}
		parts = append(parts, strings.TrimSpace(p.Name+" "+p.Version))
	}
	return strings.Join(parts, ", ")
}

func formatMs(ms int64) string {
	// SSL Labs viene en ms Unix epoch
	t := time.Unix(0, ms*int64(time.Millisecond))
	return t.Format(time.RFC3339)
}
