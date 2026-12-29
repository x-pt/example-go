package cli

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/x-pt/example-go/internal/config"
)

// Version is the application version. Release builds override it with ldflags.
var Version = "0.0.1"

type options struct {
	configFile string
}

// NewRootCmd constructs the root Cobra command.
func NewRootCmd() *cobra.Command {
	opts := &options{}
	appName := "example-go"

	cmd := &cobra.Command{
		Use:           "example-go",
		Short:         "A nice example project",
		Long:          "A nice example project",
		Version:       Version,
		SilenceUsage:  true,
		SilenceErrors: true,
		PersistentPreRunE: func(_ *cobra.Command, _ []string) error {
			cfg, err := config.Load(opts.configFile)
			if err != nil {
				return err
			}
			if name := config.AppName(cfg); name != "" {
				appName = name
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, _ []string) error {
			_, err := fmt.Fprintf(cmd.OutOrStdout(), "%s %s\n", appName, cmd.Version)
			return err
		},
	}
	cmd.PersistentFlags().StringVar(
		&opts.configFile,
		"config",
		"",
		"config file (default: platform config directory/example-go/config.yaml or ./config/config.yaml)",
	)
	return cmd
}

// ExecuteContext runs the root command with ctx.
func ExecuteContext(ctx context.Context) error {
	return NewRootCmd().ExecuteContext(ctx)
}
