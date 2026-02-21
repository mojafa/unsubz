package cli

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/unsubz/unsubz/src/di"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List added accounts",
	RunE:  runList,
}

func runList(cmd *cobra.Command, args []string) error {
	container, err := di.NewContainer()
	if err != nil {
		return err
	}
	ctx := container.Context()

	accounts, err := container.Store.ListAccounts(ctx)
	if err != nil {
		return err
	}

	if len(accounts) == 0 {
		fmt.Println("No accounts added. Run 'unsubz add gmail' (or outlook/imap) first.")
		return nil
	}

	fmt.Println("Accounts:")
	for _, a := range accounts {
		fmt.Printf("  %s | %s | %s\n", a.ID, a.Provider, a.Email)
	}
	return nil
}
