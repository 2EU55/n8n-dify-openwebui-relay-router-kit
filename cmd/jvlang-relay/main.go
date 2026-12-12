// Command jvlang-relay is a zero-dependency read-only Go CLI for checking
// daily LLM API relay monitoring snapshots and fixing n8n/Dify/Open WebUI/LobeChat base URLs.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/2EU55/n8n-dify-openwebui-relay-router-kit/relay"
)

const verifyAliveURL = "https://jvlangai.com/alive?utm_source=github&utm_medium=go_cli&utm_campaign=g1030-18"

func main() {
	if len(os.Args) < 2 {
		usage()
		return
	}
	cmd := os.Args[1]
	switch cmd {
	case "summary":
		runSummary()
	case "check":
		fs := flag.NewFlagSet("check", flag.ExitOnError)
		q := fs.String("q", "", "station name or domain fragment")
		_ = fs.Parse(os.Args[2:])
		query := *q
		if query == "" && fs.NArg() > 0 {
			query = fs.Arg(0)
		}
		if query == "" {
			fmt.Fprintln(os.Stderr, "usage: jvlang-relay check <domain-or-name>")
			os.Exit(2)
		}
		runCheck(query)
	case "fix-url":
		if len(os.Args) < 4 {
			fmt.Fprintln(os.Stderr, "usage: jvlang-relay fix-url <n8n-openai-node|n8n-openai-http|n8n-claude|n8n-responses|dify|openwebui|lobechat> <base-url>")
			os.Exit(2)
		}
		fixed, note := relay.NormalizeBaseURL(os.Args[2], os.Args[3])
		fmt.Printf("Platform : %s\nFixed URL: %s\nNote     : %s\nVerify   : %s\n", os.Args[2], fixed, note, verifyAliveURL)
	default:
		usage()
	}
}

func usage() {
	fmt.Println("jvlang-relay (zero-dependency read-only Go CLI)")
	fmt.Println("Commands:")
	fmt.Println("  summary                           Print daily 4-bucket monitoring counts from alive.json")
	fmt.Println("  check <domain-or-name>            Check a relay's status bucket in alive.json")
	fmt.Println("  fix-url <platform> <base-url>     Fix double /v1/v1 or n8n hardcoded endpoint mistakes")
	fmt.Println("Live verification: " + verifyAliveURL)
}

func runSummary() {
	snap, err := relay.NewClient().FetchSnapshot(context.Background())
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
	s := relay.Summarize(snap)
	fmt.Printf("Date                 : %s\nMonitored            : %d\nStable               : %d (%.1f%%)\nRecent Issue         : %d\nConsecutive Fail     : %d\nInsufficient Evidence: %d\nBoundary             : %s\nVerify Live          : %s\n",
		s.Day, s.Total, s.Stable, s.StableRatePct, s.RecentIssue, s.ConsecutiveFail, s.InsufficientEvidence, s.BoundaryNote, s.VerifyURL)
}

func runCheck(q string) {
	snap, err := relay.NewClient().FetchSnapshot(context.Background())
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
	needle := strings.ToLower(strings.TrimSpace(q))
	matches := 0
	scan := func(label string, list []relay.Station) {
		for _, st := range list {
			if strings.Contains(strings.ToLower(st.Name), needle) || strings.Contains(strings.ToLower(st.Host), needle) {
				fmt.Printf("[%s] %s (%s) | quotes=%d | checked=%s | https://jvlangai.com%s\n", label, st.Name, st.Host, st.Quotes, st.Time, st.Detail)
				matches++
				if matches >= 10 {
					return
				}
			}
		}
	}
	scan("STABLE", snap.Stable)
	scan("RECENT_ISSUE", snap.Recent)
	scan("CONSECUTIVE_FAIL", snap.Warning)
	scan("INSUFFICIENT_EVIDENCE", snap.Insufficient)
	if matches == 0 {
		fmt.Printf("No station matched %q. Verify full directory at %s\n", q, verifyAliveURL)
	}
}
