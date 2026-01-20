package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/victorgiudicissi/stress-test-goexpert/internal/runner"
)

func main() {
	loadTestRunner := runner.NewLoadTestRunner()

	rootCmd := &cobra.Command{
		Use:   "stress-cli",
		Short: "Ferramenta simples de teste de carga",
		RunE:  loadTestRunner.Run,
	}

	rootCmd.Flags().StringP("url", "u", "", "URL do serviço a ser testado")
	rootCmd.Flags().IntP("requests", "r", 0, "Número total de requests a serem realizados")
	rootCmd.Flags().IntP("concurrency", "c", 1, "Número de chamadas simultâneas")

	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
}
