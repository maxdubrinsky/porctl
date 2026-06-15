package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
)

func (a *App) newSSLCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "ssl",
		Short: "Retrieve SSL certificate bundles",
	}
	cmd.AddCommand(a.newSSLGetCmd())
	return cmd
}

func (a *App) newSSLGetCmd() *cobra.Command {
	var dir string
	c := &cobra.Command{
		Use:   "get <domain>",
		Short: "Download the issued SSL certificate bundle",
		Long: "Download the issued Let's Encrypt bundle for a domain.\n\n" +
			"With --out-dir, writes fullchain.pem, privkey.pem (0600) and pubkey.pem.\n" +
			"Without it, prints the certificate chain to stdout; the private key is\n" +
			"omitted unless you use -o json.",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			bundle, err := a.client().SSL.Retrieve(cmd.Context(), args[0])
			if err != nil {
				return err
			}

			if dir != "" {
				files := []struct {
					name string
					data string
					perm os.FileMode
				}{
					{"fullchain.pem", bundle.CertificateChain, 0o644},
					{"privkey.pem", bundle.PrivateKey, 0o600},
					{"pubkey.pem", bundle.PublicKey, 0o644},
				}
				for _, fl := range files {
					if err := writeSecretFile(filepath.Join(dir, fl.name), fl.data, fl.perm); err != nil {
						return err
					}
				}
				return a.success(cmd,
					fmt.Sprintf("Wrote fullchain.pem, privkey.pem, pubkey.pem to %s", dir),
					map[string]any{"status": "success", "dir": dir})
			}

			format, err := parseFormat(a.output)
			if err != nil {
				return err
			}
			if format == formatJSON {
				return renderJSON(cmd.OutOrStdout(), bundle)
			}
			out := cmd.OutOrStdout()
			fmt.Fprint(out, bundle.CertificateChain)
			if !strings.HasSuffix(bundle.CertificateChain, "\n") {
				fmt.Fprintln(out)
			}
			fmt.Fprintln(cmd.ErrOrStderr(),
				"(private key omitted; use --out-dir to save it, or -o json to print it)")
			return nil
		},
	}
	c.Flags().StringVarP(&dir, "out-dir", "d", "", "directory to write the certificate files into")
	return c
}
