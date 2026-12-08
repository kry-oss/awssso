package cmd

import (
	"context"
	"fmt"
	"os"
	"sort"

	"github.com/kry-oss/awssso/internal/awsconfig"
	"github.com/kry-oss/awssso/internal/sso"
	"github.com/kry-oss/awssso/internal/tui"
	"github.com/spf13/cobra"
)

// shellHint returns a hint string when stdout is a TTY, meaning the shell
// wrapper is not active and exported vars won't take effect.
func shellHint() string {
	fi, err := os.Stdout.Stat()
	if err != nil || (fi.Mode()&os.ModeCharDevice) == 0 {
		return ""
	}
	return "Shell integration not set up  Run: awssso setup-shell"
}

func runDefault(_ *cobra.Command, _ []string) error {
	ctx := context.Background()

	cfg, err := awsconfig.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	profiles := cfg.SSOProfiles()
	if len(profiles) == 0 {
		return fmt.Errorf("no SSO profiles configured — run `awssso setup` first")
	}

	items := make([]tui.Item, 0, len(profiles))
	for _, p := range profiles {
		session, ok := cfg.SSOSessions[p.SSOSession]
		if !ok {
			continue
		}
		desc := fmt.Sprintf("%s — %s  (%s)", p.AccountID, p.RoleName, session.Name)
		items = append(items, tui.NewItem(p.Name, desc, p))
	}

	sort.Slice(items, func(i, j int) bool { return items[i].Title() < items[j].Title() })

	chosen, err := tui.Pick("Select profile", items, currentVersion, fetchLatestVersion, shellHint())
	if err != nil {
		return err
	}
	if chosen == nil {
		fmt.Fprintln(os.Stderr, "Cancelled.")
		return nil
	}
	profile := chosen.Value.(*awsconfig.Profile)
	session := cfg.SSOSessions[profile.SSOSession]

	if _, ok := sso.LoadCachedToken(session.StartURL); !ok {
		fmt.Fprintf(os.Stderr, "Session %q not authenticated. Opening browser...\n", session.Name)
		tok, err := sso.DeviceAuth(ctx, session.StartURL, session.Region, sso.OpenBrowser)
		if err != nil {
			return fmt.Errorf("SSO auth: %w", err)
		}
		if err := sso.SaveCachedToken(&sso.CachedToken{
			StartURL:    session.StartURL,
			SessionName: session.Name,
			Region:      session.Region,
			AccessToken: tok.AccessToken,
			ExpiresAt:   tok.ExpiresAt,
		}); err != nil {
			fmt.Fprintf(os.Stderr, "Warning: could not cache token: %v\n", err)
		}
	}

	return exportProfile(profile)
}

func runDeprecated(cmd *cobra.Command, _ []string) error {
	fmt.Fprintf(os.Stderr, "Note: '%s' is no longer needed — just run `awssso`\n\n", cmd.Use)
	return cmd.Root().Help()
}
