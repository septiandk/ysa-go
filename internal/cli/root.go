package cli

import (
	"github.com/spf13/cobra"
)

var (
	cfgFile string
	Version = "0.1.0"
)

var rootCmd = &cobra.Command{
	Use:     "ysa",
	Short:   "YSA — Yet Simple Application",
	Long:    `YSA is an opinionated application platform built with GoFiber and PostgreSQL. It provides a Laravel-like developer experience for building modular backend applications.`,
	Version: Version,
}

func init() {
	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "config.yml", "config file path")
}

func Execute() error {
	return rootCmd.Execute()
}
