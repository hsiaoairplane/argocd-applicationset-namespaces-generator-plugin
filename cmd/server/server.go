package server

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

type ServerConfig struct {
	ListenAddress string `mapstructure:"listen-address"`
	ListenToken   string `mapstructure:"listen-token"`

	Local bool `mapstructure:"local"`
}

func init() {
	Cmd.PersistentFlags().String("listen-address", ":8080", "Local address to listen on")
	Cmd.PersistentFlags().String("listen-token", "", "Bearer token to authenticate requests (if needed)")

	Cmd.PersistentFlags().Bool("local", false, "Enable to use local kubectl context (for debugging)")
}

var Cmd = &cobra.Command{
	Use:   "server",
	Short: "Start plugin server",
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx := context.Background()

		config := ServerConfig{}
		if err := viper.Unmarshal(&config); err != nil {
			return err
		}

		if config.ListenToken == "" {
			slog.Warn("No listen token configured, requests are not authenticated")
		}

		http.HandleFunc("/api/v1/getparams.execute", config.secretsHandler(ctx))

		slog.Info("Server starting...", "listenAddress", config.ListenAddress)
		srv := &http.Server{
			Addr:              config.ListenAddress,
			ReadHeaderTimeout: 5 * time.Second,
			ReadTimeout:       10 * time.Second,
			WriteTimeout:      60 * time.Second,
			IdleTimeout:       60 * time.Second,
		}
		if err := srv.ListenAndServe(); err != nil {
			slog.Error("Server Failure", "err", err)
			return err
		}
		return nil
	},
}
