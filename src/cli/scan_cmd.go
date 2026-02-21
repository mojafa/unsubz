package cli

import (
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/spf13/cobra"
	"github.com/unsubz/unsubz/src/di"
	"github.com/unsubz/unsubz/src/domain/models"
)

var (
	scanLimit int
	scanFlat  bool
)

func init() {
	scanCmd.Flags().IntVar(&scanLimit, "limit", 500, "Max messages to scan per account")
	scanCmd.Flags().BoolVar(&scanFlat, "flat", false, "Show each email individually (default: group by sender)")
}

var scanCmd = &cobra.Command{
	Use:   "scan",
	Short: "Scan emails for List-Unsubscribe headers",
	RunE:  runScan,
}

// transactionalKeywords – if subject contains these, likely account/banking (not marketing)
var transactionalKeywords = []string{
	"payment", "receipt", "invoice", "account", "verify", "verification",
	"password", "security", "login", "unauthorized", "new device", "device",
	"scheduled", "deposit", "transaction", "card", "statement", "order confirmation",
}

func looksTransactional(subject string) bool {
	s := strings.ToLower(subject)
	for _, kw := range transactionalKeywords {
		if strings.Contains(s, kw) {
			return true
		}
	}
	return false
}

func runScan(cmd *cobra.Command, args []string) error {
	container, err := di.NewContainer()
	if err != nil {
		return err
	}

	if scanLimit > 100 {
		fmt.Fprintf(os.Stderr, "Scanning up to %d messages (this may take a minute)...\n", scanLimit)
	}

	result, err := container.ScanInteractor.Scan(container.Context(), scanLimit)
	if err != nil {
		return err
	}

	for _, err := range result.Errors {
		fmt.Fprintf(os.Stderr, "warning: %v\n", err)
	}

	if len(result.Subscriptions) == 0 {
		fmt.Println("No subscriptions found.")
		return nil
	}

	if err := container.Store.SaveLastScan(container.Context(), result.Subscriptions); err != nil {
		fmt.Fprintf(os.Stderr, "warning: could not cache scan results: %v\n", err)
	}

	if scanFlat {
		printFlat(result.Subscriptions)
	} else {
		printGrouped(result.Subscriptions)
	}
	return nil
}

func printFlat(subs []*models.Subscription) {
	fmt.Printf("Found %d subscriptions\n", len(subs))
	for i, sub := range subs {
		mark := ""
		if looksTransactional(sub.Subject) {
			mark = " ⚠️"
		}
		fmt.Printf("  %d. [%s] %s - %s%s\n", i+1, sub.ID, sub.Sender, sub.Subject, mark)
		if sub.Unsubscribe != nil && sub.Unsubscribe.OneClickURL != "" {
			fmt.Printf("      One-click: %s\n", sub.Unsubscribe.OneClickURL)
		}
	}
	fmt.Println("\nRun: unsubz unsubscribe <id>")
}

func printGrouped(subs []*models.Subscription) {
	bySender := make(map[string][]*models.Subscription)
	for _, sub := range subs {
		bySender[sub.Sender] = append(bySender[sub.Sender], sub)
	}

	// Sort senders by email count (noisiest first)
	type pair struct {
		sender string
		list   []*models.Subscription
	}
	var ordered []pair
	for sender, list := range bySender {
		ordered = append(ordered, pair{sender, list})
	}
	sort.Slice(ordered, func(i, j int) bool {
		return len(ordered[i].list) > len(ordered[j].list)
	})

	fmt.Printf("Found %d subscriptions (%d emails)\n\n", len(bySender), len(subs))
	fmt.Println("⚠️ = may be transactional (payment, account, etc.) – think before unsubscribing")
	fmt.Println()

	i := 1
	for _, p := range ordered {
		sender, list := p.sender, p.list
		hasTransactional := false
		for _, sub := range list {
			if looksTransactional(sub.Subject) {
				hasTransactional = true
				break
			}
		}
		mark := ""
		if hasTransactional {
			mark = " ⚠️"
		}
		fmt.Printf("%d. %s (%d emails)%s\n", i, sender, len(list), mark)
		for _, sub := range list {
			tx := ""
			if looksTransactional(sub.Subject) {
				tx = " ⚠️"
			}
			fmt.Printf("   [%s] %s%s\n", sub.ID, truncate(sub.Subject, 60), tx)
		}
		fmt.Println()
		i++
	}
	fmt.Println("Run: unsubz unsubscribe <id>")
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max-3] + "..."
}
