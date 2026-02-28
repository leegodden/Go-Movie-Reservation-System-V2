package cmd

import (
	"fmt"
	"os"

	"github.com/go-kit/log"
	"github.com/mitchellh/go-homedir"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var (
	// stores the tag of the current branch; falls back to branch 
	// name when no tag is present.
	GitTag string
	// Stores the most recent commit hash.
	GitCommit string

	rootCmd = &cobra.Command{
		Use:   "ticketing",
		Short: "REST API for booking cinema tickets",
	}

	cfgFile string
	Logger  log.Logger
)

// Execute runs the CLI application by executing the root command.
// It parses flags and arguments, runs the command logic, and exits with an 
// error if something goes wrong.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

func init() {
	cobra.OnInitialize(initConfig)
	initLogger()
	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file, default is ~/.ticketing.yaml")
}

func initLogger() {
	Logger = log.NewLogfmtLogger(log.NewSyncWriter(os.Stderr))
	Logger = log.With(Logger, "ts", log.DefaultTimestampUTC, "caller", log.DefaultCaller)
	_ = Logger.Log("msg", "starting", "git_tag", GitTag, "git_commit", GitCommit)
}

func initConfig() {
	if cfgFile != "" {
		viper.SetConfigFile(cfgFile)
	} else {
		home, err := homedir.Dir()
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
		viper.AddConfigPath(home)
		viper.SetConfigName(".ticketing")
	}

	// Allow all config values to be overridden by environment variables prefixed with TICKETING_.
	// e.g. TICKETING_DB_DSN overrides the db_dsn config key.
	viper.SetEnvPrefix("TICKETING")
	viper.AutomaticEnv()

	if err := viper.ReadInConfig(); err == nil {
		fmt.Println("Using config file:", viper.ConfigFileUsed())
	}
}
