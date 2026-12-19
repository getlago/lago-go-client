package lago

import "testing"

func TestSetUseIngestService_RestoresDefaultBaseURL(t *testing.T) {
	const want = "https://api.getlago.com/api/v1"

	tests := map[string]*Client{
		"disable on a new client":      New().SetUseIngestService(false),
		"enable then disable":          New().SetUseIngestService(true).SetUseIngestService(false),
		"custom base URL, then toggle": New().SetBaseURL("https://api.getlago.com").SetUseIngestService(true).SetUseIngestService(false),
	}

	for name, c := range tests {
		t.Run(name, func(t *testing.T) {
			if got := c.HttpClient.BaseURL; got != want {
				t.Errorf("HttpClient.BaseURL = %q, want %q", got, want)
			}
			if got := c.IngestHttpClient.BaseURL; got != want {
				t.Errorf("IngestHttpClient.BaseURL = %q, want %q", got, want)
			}
		})
	}
}

func TestSetUseIngestService_EnableUsesIngestHost(t *testing.T) {
	c := New().SetUseIngestService(true)

	if got, want := c.IngestHttpClient.BaseURL, "https://ingest.getlago.com/api/v1"; got != want {
		t.Errorf("IngestHttpClient.BaseURL = %q, want %q", got, want)
	}
	if got, want := c.HttpClient.BaseURL, "https://api.getlago.com/api/v1"; got != want {
		t.Errorf("HttpClient.BaseURL = %q, want %q", got, want)
	}
}
