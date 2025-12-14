package ssllabs

type AnalyzeResponse struct {
	Host          string `json:"host"`
	Status        string `json:"status"`
	StatusMessage string `json:"statusMessage"`
	StartTime     int64  `json:"startTime"`
	TestTime      int64  `json:"testTime"`

	Endpoints []Endpoint `json:"endpoints"`
	Errors    []ApiError `json:"errors"`
}

type Endpoint struct {
	IPAddress string `json:"ipAddress"`
	Status    string `json:"status"`
	Grade     string `json:"grade"`
}

type ApiError struct {
	Message string `json:"message"`
}
