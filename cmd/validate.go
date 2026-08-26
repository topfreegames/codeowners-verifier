package cmd

import (
	"fmt"
	"os"

	log "github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"github.com/topfreegames/codeowners-verifier/pkg/providers"
	"github.com/topfreegames/codeowners-verifier/pkg/verifier"
)

// validateCmd represents the validate command
var validateCmd = &cobra.Command{
	Use:   "validate provider",
	Short: "Validate the integrity of a CODEOWNERS file",
	Long: fmt.Sprintf(`Check if every entry on the CODEOWNERS file exists on the provider.
Valid providers: %v`, providers.ListProviders()),
	Args: cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		client, err := providers.InitProvider(args[0], cmd.Flag(token).Value.String(), cmd.Flag(baseurl).Value.String())
		if err != nil {
			log.Fatalf("Could not initialize provider: %s", err)
		}
		valid, err := verifier.ValidateCodeownerFile(client, cmd.Flag(codeowners).Value.String(), viper.GetStringSlice(ignorepaths))
		if err != nil {
			log.Fatalf("Error reading CODEOWNERS file contents: %s", err)
		}
		if valid {
			log.Info("Valid CODEOWNERS file")
			os.Exit(0)
		} else {
			log.Fatal("Invalid CODEOWNERS file")
		}
	},
}

func init() {
	validateCmd.Flags().StringSlice(ignorepaths, viper.GetStringSlice(ignorepaths),
		"Comma separated list of CODEOWNERS paths allowed not to exist yet (Defaults to CODEOWNER_IGNORE_PATHS env var)")
	if err := viper.BindPFlag(ignorepaths, validateCmd.Flags().Lookup(ignorepaths)); err != nil {
		log.Fatal("error binding viper for flag CODEOWNER_IGNORE_PATHS")
	}
	rootCmd.AddCommand(validateCmd)
        log.SetFormatter(&log.TextFormatter{TimestampFormat: "2006-01-02 15:04:05.000", FullTimestamp: true})
}
