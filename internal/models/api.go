package models

type APITest struct {
	Name           string `yaml:"name"`
	Method         string `yaml:"method"`
	URL            string `yaml:"url"`
	ExpectedStatus int    `yaml:"expected_status"`
}

type APIResult struct {
	Name           string
	Success        bool
	StatusCode     int
	ExpectedStatus int
	Error          string
	ResponseBody   string
}
