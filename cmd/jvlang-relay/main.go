// Command jvlang-relay is a ~200-token lightweight Go CLI for checking
// daily LLM API relay survival and fixing n8n/Dify/Open WebUI/LobeChat base URLs.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/2EU55/n8n-dify-openwebui-relay-router-kit/relay"
)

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
			fmt.Fprintln(os.Stderr, "usage: jvlang-relay fix-url <n8n-claude|n8n-openai|dify|openwebui|lobechat> <base-url>")
			os.Exit(2)
		}
		fixed, note := relay.NormalizeBaseURL(os.Args[2], os.Args[3])
		fmt.Printf("Platform : %s
Fixed URL: %s
Note     : %s
Verify   : https://jvlangai.com/alive?utm_source=pkg_go_dev
", os.Args[2], fixed, note)
	default:
		usage()
	}
}

func usage() {
	fmt.Println("jvlang-relay (Go lightweight CLI, ~200 tokens vs 55k-token heavy MCP servers)")
	fmt.Println("Commands:")
	fmt.Println("  summary                           Print daily survival counts across 775 monitored relays")
	fmt.Println("  check <domain-or-name>            Check whether a relay is stable, recently down, or 3d+ offline")
	fmt.Println("  fix-url <platform> <base-url>     Fix double /v1/v1 or n8n hardcoded endpoint mistakes")
	fmt.Println("Live verification: https://jvlangai.com/alive?utm_source=pkg_go_dev")
}

func runSummary() {
	snap, err := relay.NewClient().FetchSnapshot(context.Background())
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v
", err)
		os.Exit(1)
	}
	s := relay.Summarize(snap)
	fmt.Printf("Date        : %s
Monitored   : %d
Online      : %d (%.1f%%)
Recent Down : %d
3d+ Warning : %d
Verify Live : %s
",
		s.Day, s.Total, s.Online, s.SurvivalRate, s.RecentDown, s.WarningDown, s.VerifyURL)
}

func runCheck(q string) {
	snap, err := relay.NewClient().FetchSnapshot(context.Background())
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v
", err)
		os.Exit(1)
	}
	needle := strings.ToLower(strings.TrimSpace(q))
	matches := 0
	scan := func(label string, list []relay.Station) {
		for _, st := range list {
			if strings.Contains(strings.ToLower(st.Name), needle) || strings.Contains(strings.ToLower(st.Host), needle) {
				fmt.Printf("[%s] %s (%s) | quotes=%d | checked=%s | https://jvlangai.com%s
", label, st.Name, st.Host, st.Quotes, st.Time, st.Detail)
				matches++
				if matches >= 10 {
					return
				}
			}
		}
	}
	scan("ONLINE", snap.Stable)
	scan("RECENT_DOWN", snap.Recent)
	scan("3D+_WARNING", snap.Warning)
	if matches == 0 {
		fmt.Printf("No station matched %q. Verify full directory at https://jvlangai.com/alive?utm_source=pkg_go_dev
", q)
	}
}
