/*
Copyright © 2023 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"
	"log/slog"
	"os"

	"github.com/k8s-school/ktbx/internal"
	"github.com/k8s-school/ktbx/resources"
	"github.com/spf13/cobra"
)

// kubectlDefaultVersion follows the default node image of kindDefaultVersion
// (kind v0.31.0: kindest/node v1.35.0): kubectl supports one minor version of
// skew with the API server. Bump both together.
const kubectlDefaultVersion = "v1.35.11"

var kubectlVersion string

type KubectlInstallConfig struct {
	KubectlVersion string
}

// kubectlCmd represents the kubectl command
var kubectlCmd = &cobra.Command{
	Use:   "kubectl",
	Short: "Install Kubectl on the client machine",
	Long:  `Install Kubectl on the client machine. Sudo access is required to install components on the client machine.`,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("Install kubectl")

		k := KubectlInstallConfig{
			KubectlVersion: kubectlVersion,
		}

		script, err := internal.FormatTemplate(resources.KubectlInstallScript, k)
		if err != nil {
			slog.Error("Error while formatting kubectl install script", "error", err)
			os.Exit(1)
		}

		_, _, err = ExecCmd(script, false)
		if err != nil {
			slog.Error("Error while installing kubectl", "error", err)
			os.Exit(1)
		}
	},
}

func init() {
	installCmd.AddCommand(kubectlCmd)

	kubectlCmd.Flags().StringVar(&kubectlVersion, "kubectl-version", kubectlDefaultVersion, "Kubectl version to install")

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// helmCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// helmCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
