package report

type Report struct {
	Host            string
	Status          string
	StatusMessage   string
	EngineVersion   string
	CriteriaVersion string
	StartTimeMs     int64
	TestTimeMs      int64

	Endpoints []EndpointReport
}

type EndpointReport struct {
	IPAddress     string
	ServerName    string
	StatusMessage string
	Grade         string
	HasWarnings   bool
	DurationMs    int64

	// Detalles útiles (subset)
	Protocols []Protocol
	Cert      *CertificateSummary
	HSTS      string
}

type Protocol struct {
	Name    string
	Version string
}

type CertificateSummary struct {
	Subject       string
	IssuerSubject string
	NotBeforeMs   int64
	NotAfterMs    int64
	KeyAlg        string
	KeySize       int
	SigAlg        string
}

type analyzeFull struct {
	Host            string         `json:"host"`
	Status          string         `json:"status"`
	StatusMessage   string         `json:"statusMessage"`
	EngineVersion   string         `json:"engineVersion"`
	CriteriaVersion string         `json:"criteriaVersion"`
	StartTime       int64          `json:"startTime"`
	TestTime        int64          `json:"testTime"`
	Endpoints       []endpointFull `json:"endpoints"`
}

type endpointFull struct {
	IPAddress     string `json:"ipAddress"`
	ServerName    string `json:"serverName"`
	StatusMessage string `json:"statusMessage"`
	Grade         string `json:"grade"`
	HasWarnings   bool   `json:"hasWarnings"`
	Duration      int64  `json:"duration"`

	Details endpointDetails `json:"details"`
}

type endpointDetails struct {
	Protocols []protocolFull `json:"protocols"`

	Cert certFull `json:"cert"`

	HstsPolicy hstsPolicyFull `json:"hstsPolicy"`
}

type protocolFull struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

type certFull struct {
	Subject       string `json:"subject"`
	IssuerSubject string `json:"issuerSubject"`
	NotBefore     int64  `json:"notBefore"`
	NotAfter      int64  `json:"notAfter"`
	KeyAlg        string `json:"keyAlg"`
	KeySize       int    `json:"keySize"`
	SigAlg        string `json:"sigAlg"`
}

type hstsPolicyFull struct {
	Status string `json:"status"`
}
