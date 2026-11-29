package main

import (
	"errors"
	"fmt"
	"log"
	"os"

	mettryc "github.com/jeanphilipperuijs/mettryc/internal/mettryc"
	"github.com/prometheus/common/model"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var Version = "dev"

func main() {
	var cfgFile string
	var colorFlag string
	var showHistory bool

	rootCmd := &cobra.Command{
		Use:     "mettryc",
		Short:   "Terminal dashboard for Prometheus and Thanos metrics",
		Version: Version,
		RunE: func(cmd *cobra.Command, args []string) error {
			if showHistory {
				historyPath, err := mettryc.DefaultQueryHistoryPath()
				if err != nil {
					return err
				}
				history, err := mettryc.LoadQueryHistory(historyPath)
				if err != nil {
					return err
				}
				for i := len(history) - 1; i >= 0; i-- {
					fmt.Println(history[i])
				}
				return nil
			}
			colors, err := mettryc.ParseColors(viper.GetString("colors"))
			if err != nil {
				return err
			}
			historyPath, err := mettryc.DefaultQueryHistoryPath()
			if err != nil {
				return err
			}
			return mettryc.Run(
				viper.GetString("url"),
				viper.GetString("query"),
				model.LabelName(viper.GetString("label")),
				viper.GetInt("hours"),
				mettryc.Options{
					Pagination:  viper.GetInt("pagination"),
					Merge:       viper.GetBool("merge"),
					Colors:      colors,
					Refresh:     viper.GetDuration("refresh"),
					HistoryPath: historyPath,
					Timezone:    viper.GetString("timezone"),
				},
			)
		},
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			if cfgFile != "" {
				viper.SetConfigFile(cfgFile)
			} else if home, err := os.UserHomeDir(); err == nil {
				viper.AddConfigPath(home)
				viper.SetConfigName(".mettryc")
			}
			viper.SetConfigType("yaml")
			viper.SetEnvPrefix("METTRYC")
			viper.AutomaticEnv()

			if err := viper.ReadInConfig(); err != nil {
				var notFound viper.ConfigFileNotFoundError
				if !errors.As(err, &notFound) {
					return fmt.Errorf("read config: %w", err)
				}
			}
			return nil
		},
	}

	flags := rootCmd.PersistentFlags()
	flags.StringVar(&cfgFile, "config", "", "config file (default is $HOME/.mettryc.yaml)")
	flags.String("url", "", "Prometheus or Thanos URL")
	flags.String("query", "", "PromQL range query")
	flags.String("label", "name", "series label to use as the graph title")
	flags.Int("hours", 2, "time range to display in hours")
	flags.Int("pagination", mettryc.MaxSeriesPerPage, "maximum series per page (1-32; limited by terminal size)")
	flags.Bool("merge", true, "overlay series in one chart; false shows separate charts")
	flags.StringVar(&colorFlag, "colors", mettryc.DefaultColors, "comma-separated chart colors (names or 0-255 values)")
	flags.Duration("refresh", mettryc.DefaultRefreshInterval, "dashboard refresh interval (for example 10s or 1m)")
	flags.BoolVar(&showHistory, "history", false, "list recently used PromQL queries")
	flags.String("timezone", "Local", "timezone for chart labels (IANA name or Local)")

	for _, name := range []string{"url", "query", "label", "hours", "pagination", "merge", "colors", "refresh", "timezone"} {
		if err := viper.BindPFlag(name, flags.Lookup(name)); err != nil {
			log.Fatal(err)
		}
	}

	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
