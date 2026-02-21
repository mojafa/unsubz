package cli

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/unsubz/unsubz/src/di"
)

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialize unsubz config directory",
	RunE:  runInit,
}

func runInit(cmd *cobra.Command, args []string) error {
	container, err := di.NewContainer()
	if err != nil {
		return err
	}

	if err := container.Store.EnsureDir(); err != nil {
		return err
	}

	fmt.Printf("Initialized config at %s\n", container.Cfg.ConfigDir)
	fmt.Println("\nNext steps:")
	fmt.Println("  1. Add an account: unsubz add gmail")
	fmt.Println("  2. Scan for subscriptions: unsubz scan")
	fmt.Println("  3. Unsubscribe: unsubz list, then unsubz unsubscribe <id>")
	return nil
}
