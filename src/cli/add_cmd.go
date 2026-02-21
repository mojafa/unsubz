package cli

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"github.com/unsubz/unsubz/src/di"
)

var addCmd = &cobra.Command{
	Use:   "add [provider]",
	Short: "Add an email account (gmail, outlook, imap)",
	Args:  cobra.MaximumNArgs(1),
	RunE:  runAdd,
}

func runAdd(cmd *cobra.Command, args []string) error {
	provider := ""
	if len(args) > 0 {
		provider = strings.ToLower(args[0])
	} else {
		fmt.Println("Provider: gmail | outlook | imap")
		fmt.Print("Choose provider: ")
		provider = strings.ToLower(readLine())
	}
	if provider == "" {
		return fmt.Errorf("provider required (gmail, outlook, or imap)")
	}
	container, err := di.NewContainer()
	if err != nil {
		return err
	}
	ctx := container.Context()

	switch provider {
	case "gmail":
		fmt.Println("Gmail uses OAuth. Create a client at https://console.cloud.google.com")
		fmt.Println("Use 'Desktop app' type, add redirect URI: http://localhost:8080/callback")
		fmt.Print("Client ID: ")
		clientID := readLine()
		fmt.Print("Client Secret: ")
		clientSecret := readLine()
		return container.AddAccountInteractor.AddGmail(ctx, clientID, clientSecret)
	case "outlook":
		fmt.Println("Outlook uses OAuth with device code flow.")
		fmt.Println("Register app at https://entra.microsoft.com")
		fmt.Print("Client ID: ")
		clientID := readLine()
		fmt.Print("Client Secret: ")
		clientSecret := readLine()
		return container.AddAccountInteractor.AddOutlook(ctx, clientID, clientSecret)
	case "imap":
		return container.AddAccountInteractor.AddIMAP(ctx)
	default:
		return fmt.Errorf("unknown provider: %s (use gmail, outlook, or imap)", provider)
	}
}

func readLine() string {
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Scan()
	return strings.TrimSpace(scanner.Text())
}
