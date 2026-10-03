package root

import (
	"github.com/sikalabs/mon/pkg/config"
	"github.com/sikalabs/mon/version"
	"github.com/spf13/cobra"
)

var Cmd = &cobra.Command{
	Use:   "mon",
	Short: "mon, " + version.Version,
}

func init() {
	Cmd.PersistentFlags().StringVarP(
		&config.ConfigFile,
		"config",
		"c",
		"",
		"Path to config file (or use MON_CONFIG env var)",
	)
}
