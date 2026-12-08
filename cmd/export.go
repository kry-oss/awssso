package cmd

import (
	"fmt"
	"os"

	"github.com/kry-oss/awssso/internal/awsconfig"
)

func exportProfile(profile *awsconfig.Profile) error {
	fmt.Printf("export AWS_PROFILE=%s\n", profile.Name)
	fmt.Println("unset AWS_ACCESS_KEY_ID AWS_SECRET_ACCESS_KEY AWS_SESSION_TOKEN")
	fmt.Fprintf(os.Stderr, "Active profile: %s (%s — %s, %s)\n", profile.Name, profile.AccountID, profile.RoleName, profile.Region)
	return nil
}
