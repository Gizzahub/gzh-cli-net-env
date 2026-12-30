package netenv

import (
	"bytes"
	"github.com/gizzahub/gzh-cli-net-env/pkg/netenv"
	"strings"
	"testing"

	"github.com/gizzahub/gzh-cli-core/cli"
	"github.com/spf13/cobra"
)

func TestCLIOutputPolicy(t *testing.T) {
	root := NewRootCmd()
	cli.DeclareCobraBuiltins(root)
	if err := cli.ValidateOutputTree(root); err != nil {
		t.Fatal(err)
	}
	missing := &cobra.Command{Use: "unclassified-output", Hidden: true}
	root.AddCommand(missing)
	defer root.RemoveCommand(missing)
	if cli.ValidateOutputTree(root) == nil {
		t.Fatal("unclassified hidden command accepted")
	}
}

func TestDocumentConflictBeforeExecution(t *testing.T) {
	root := NewRootCmd()
	root.SilenceErrors = true
	root.SetArgs([]string{"status", "--json", "--summary", "--full"})
	if err := root.Execute(); err == nil || !strings.Contains(err.Error(), "--summary") {
		t.Fatalf("conflicting selections: %v", err)
	}
}

func TestPublicStatusDocument(t *testing.T) {
	const secret = "private-fixture-value"
	status := &netenv.NetworkStatus{Profile: &netenv.NetworkProfile{Name: "office", Components: netenv.NetworkComponents{Proxy: &netenv.ProxyConfig{Auth: &netenv.ProxyAuth{Password: secret}}}},
		Components: netenv.ComponentStatuses{Proxy: &netenv.ComponentStatus{Details: map[string]any{"https": "https://user:" + secret + "@proxy.invalid"}, Error: secret}},
		Health:     netenv.HealthStatus{Issues: []string{secret}}}
	for _, options := range []cli.OutputOptions{{Format: "json"}, {Format: "json", Summary: true, Compact: true}, {Format: "yaml"}} {
		var buf bytes.Buffer
		if err := cli.NewOutput().SetWriter(&buf).SetOptions(options).Print(statusDocument(status, options.Summary)); err != nil {
			t.Fatal(err)
		}
		if strings.Contains(buf.String(), secret) || !strings.Contains(buf.String(), "office") {
			t.Fatal("unsafe or missing status fields")
		}
	}
}
