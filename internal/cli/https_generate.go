package cli

import (
	"fmt"
	"log"

	"github.com/spf13/cobra"
	"github.com/septiandk/ysa-go/internal/tls"
)

var httpsGenerateCmd = &cobra.Command{
	Use:   "https:generate",
	Short: "Generate a self-signed SSL certificate",
	Long:  `Generate a self-signed TLS certificate and private key for HTTPS development.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		certPath := "certs/server.crt"
		keyPath := "certs/server.key"
		hosts := []string{"localhost", "127.0.0.1"}

		if err := tls.GenerateSelfSignedCert(certPath, keyPath, hosts); err != nil {
			return fmt.Errorf("failed to generate certificate: %w", err)
		}

		log.Printf("Certificate generated:\n   Cert: %s\n   Key:  %s\n", certPath, keyPath)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(httpsGenerateCmd)
}
