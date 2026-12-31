/*
Copyright © 2023 Fabrice Jammes fabrice.jammes@k8s-school.fr
*/
package cmd

import (
	"log/slog"
	"os"

	"github.com/k8s-school/ktbx/internal"
	"github.com/k8s-school/ktbx/resources"
	"github.com/spf13/cobra"
)

var prometheusMemory string

type PrometheusInstallConfig struct {
	// Memory request and limit of the Prometheus server, empty for none
	Memory string
}

// prometheusCmd represents the argocd command
var prometheusCmd = &cobra.Command{
	Use:     "prometheus",
	Aliases: []string{"prom"},
	Short:   "Install Prometheus",
	Long:    `Install Prometheus`,
	Run: func(cmd *cobra.Command, args []string) {
		slog.Info("Install Prometheus")

		script, err := internal.FormatTemplate(resources.PrometheusInstallScript, PrometheusInstallConfig{
			Memory: prometheusMemory,
		})
		if err != nil {
			slog.Error("Error while formatting Prometheus install script", "error", err)
			os.Exit(1)
		}

		_, _, err = ExecCmd(script, false)
		if err != nil {
			slog.Error("Error while installing Prometheus", "error", err)
			os.Exit(1)
		}
	},
}

func init() {
	installCmd.AddCommand(prometheusCmd)

	prometheusCmd.Flags().StringVar(&prometheusMemory, "memory", "", "Memory request and limit of the Prometheus server, e.g. 3Gi (default: none)")

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// argocdCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// argocdCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
