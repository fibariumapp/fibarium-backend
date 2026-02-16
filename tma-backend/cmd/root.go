package cmd

import (
	"os"

	"tma-backend/internal/app/tgapp"
	"tma-backend/internal/app/tgbot"
	"tma-backend/internal/app/tgbot_chats"

	"github.com/spf13/cobra"
)

const (
	serviceName   = "fibarium"
	tgbotCmd      = "tgbot"       // api for TELEGRAM BOT (webhooks / polling)
	tgappCmd      = "tgapp"       // api for TELEGRAM MINI APP
	tgappAdminCmd = "tgbot-admin" // api for TELEGRAM BOT ADMIN
)

var startTgbotCmd = &cobra.Command{
	Use: tgbotCmd,
	Run: func(cmd *cobra.Command, args []string) {
		tgbot.StartService()
	},
}

var startTgappCmd = &cobra.Command{
	Use: tgappCmd,
	Run: func(cmd *cobra.Command, args []string) {
		tgapp.StartService()
	},
}

var startTgbotAdminCmd = &cobra.Command{
	Use: tgappAdminCmd,
	Run: func(cmd *cobra.Command, args []string) {
		tgbot_chats.StartService()
	},
}

func init() {
	rootCmd.PersistentPreRunE = func(cmd *cobra.Command, args []string) error {
		return nil
	}
	rootCmd.AddCommand(startTgbotCmd)
	rootCmd.AddCommand(startTgappCmd)
	rootCmd.AddCommand(startTgbotAdminCmd)
}

var rootCmd = &cobra.Command{
	Use:               serviceName,
	CompletionOptions: cobra.CompletionOptions{DisableDefaultCmd: true},
}

func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}
