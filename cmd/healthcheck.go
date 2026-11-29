package cmd

import (
	"fmt"
	"net"
	"net/http"
	"time"

	"github.com/spf13/cobra"
)

var healthcheckCmd = &cobra.Command{
	Use:   "healthcheck",
	Short: "Check that a local caisson server is up",
	Long: `Call the local server's /healthz endpoint and exit 0 if it answers 200 OK,
or 1 otherwise.

The container image has no shell or curl, so Docker's HEALTHCHECK runs this
command instead. It reads the port from CAISSON_ADDR, like serve does.`,
	Args:          cobra.NoArgs,
	SilenceUsage:  true,
	SilenceErrors: true,
	RunE: func(_ *cobra.Command, _ []string) error {
		url, err := healthzURL(envString("CAISSON_ADDR", defaultAddr))
		if err != nil {
			return err
		}
		client := &http.Client{Timeout: 3 * time.Second}
		resp, err := client.Get(url)
		if err != nil {
			return err
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			return fmt.Errorf("%s returned %s", url, resp.Status)
		}
		return nil
	},
}

// healthzURL turns a listen address such as ":8080" or "0.0.0.0:8080" into
// a URL that reaches the server from inside the same container.
func healthzURL(addr string) (string, error) {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return "", fmt.Errorf("invalid CAISSON_ADDR %q: %w", addr, err)
	}
	if host == "" || host == "0.0.0.0" || host == "::" {
		host = "127.0.0.1"
	}
	return "http://" + net.JoinHostPort(host, port) + "/healthz", nil
}

func init() {
	rootCmd.AddCommand(healthcheckCmd)
}
