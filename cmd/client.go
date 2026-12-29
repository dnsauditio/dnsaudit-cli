package cmd

import (
	"fmt"
	"os"

	"github.com/dnsaudit/cli/internal/api"
	"github.com/dnsaudit/cli/internal/config"
)

// newAPIClient builds the API client, or exits when DNSAUDIT_BASE_URL is not usable.
func newAPIClient(apiKey string) *api.Client {
	baseURL, err := config.BaseURL(api.DefaultBaseURL)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
	return api.NewClient(apiKey, baseURL)
}
