package cli

import (
	"fmt"
	"os/exec"
	"runtime"
	"strings"

	"github.com/spf13/cobra"
	"github.com/unsubz/unsubz/src/di"
	"github.com/unsubz/unsubz/src/domain/models"
)

var (
	unsubAll    bool
	unsubSender string
	unsubBrowser bool
)

func init() {
	unsubscribeCmd.Flags().BoolVar(&unsubAll, "all", false, "Unsubscribe from all subscriptions in last scan")
	unsubscribeCmd.Flags().StringVar(&unsubSender, "sender", "", "Unsubscribe from all emails matching sender (partial, case-insensitive)")
	unsubscribeCmd.Flags().BoolVar(&unsubBrowser, "browser", false, "Open unsubscribe links in default browser (for manual click when one-click fails)")
}

var unsubscribeCmd = &cobra.Command{
	Use:   "unsubscribe [subscription-id...]",
	Short: "Unsubscribe from subscription(s). Use IDs from scan, or --all / --sender",
	Args:  cobra.ArbitraryArgs,
	RunE:  runUnsubscribe,
}

func runUnsubscribe(cmd *cobra.Command, args []string) error {
	if unsubAll && unsubSender != "" {
		return fmt.Errorf("cannot use --all and --sender together")
	}
	if (unsubAll || unsubSender != "") && len(args) > 0 {
		return fmt.Errorf("cannot mix IDs with --all or --sender")
	}
	if !unsubAll && unsubSender == "" && len(args) == 0 {
		return fmt.Errorf("provide at least one subscription ID, or use --all or --sender")
	}

	container, err := di.NewContainer()
	if err != nil {
		return err
	}
	ctx := container.Context()

	subs, err := container.Store.LoadLastScan(ctx)
	if err != nil {
		return fmt.Errorf("load scan: %w", err)
	}
	if len(subs) == 0 {
		return fmt.Errorf("no scan results found - run 'unsubz scan' first")
	}

	var toUnsub []*models.Subscription
	switch {
	case unsubAll:
		toUnsub = subs
	case unsubSender != "":
		needle := strings.ToLower(unsubSender)
		for _, s := range subs {
			if strings.Contains(strings.ToLower(s.Sender), needle) {
				toUnsub = append(toUnsub, s)
			}
		}
		if len(toUnsub) == 0 {
			return fmt.Errorf("no subscriptions match sender %q", unsubSender)
		}
	default:
		for _, id := range args {
			var found *models.Subscription
			for _, s := range subs {
				if s.ID == id {
					found = s
					break
				}
			}
			if found == nil {
				return fmt.Errorf("subscription id %q not found - run 'unsubz scan' to refresh", id)
			}
			toUnsub = append(toUnsub, found)
		}
	}

	if unsubBrowser {
		return runUnsubscribeBrowser(cmd, toUnsub)
	}

	var failed []string
	for _, sub := range toUnsub {
		if err := container.UnsubscribeInteractor.Unsubscribe(ctx, sub); err != nil {
			fmt.Fprintf(cmd.ErrOrStderr(), "failed %s: %v\n", sub.ID, err)
			failed = append(failed, sub.ID)
			continue
		}
		fmt.Printf("Unsubscribed: %s - %s\n", sub.Sender, truncateSubj(sub.Subject))
	}
	if len(failed) > 0 {
		return fmt.Errorf("%d failed (links may be expired)", len(failed))
	}
	return nil
}

// runUnsubscribeBrowser opens each subscription's unsubscribe URL in the default browser.
func runUnsubscribeBrowser(cmd *cobra.Command, subs []*models.Subscription) error {
	seen := make(map[string]bool)
	var openCmd string
	switch runtime.GOOS {
	case "darwin":
		openCmd = "open"
	case "linux", "freebsd", "netbsd", "openbsd":
		openCmd = "xdg-open"
	default:
		return fmt.Errorf("--browser not supported on %s (use darwin or linux)", runtime.GOOS)
	}

	for _, sub := range subs {
		if sub.Unsubscribe == nil {
			continue
		}
		url := sub.Unsubscribe.OneClickURL
		if url == "" && len(sub.Unsubscribe.URLs) > 0 {
			url = sub.Unsubscribe.URLs[0]
		}
		if url == "" || seen[url] {
			continue
		}
		seen[url] = true

		c := exec.Command(openCmd, url)
		if err := c.Start(); err != nil {
			fmt.Fprintf(cmd.ErrOrStderr(), "failed to open %s: %v\n", sub.Sender, err)
			continue
		}
		fmt.Printf("Opened: %s - %s\n", sub.Sender, truncateSubj(sub.Subject))
	}

	fmt.Println("\nClick 'Unsubscribe' in each browser tab, then close when done.")
	return nil
}

func truncateSubj(s string) string {
	if len(s) <= 50 {
		return s
	}
	return s[:47] + "..."
}

