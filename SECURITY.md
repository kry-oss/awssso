# Security Policy

## Reporting a vulnerability

Please do not open a public issue for security problems. Report them privately through
GitHub's [private vulnerability reporting](https://github.com/kry-oss/awssso/security/advisories/new)
for this repository. Include the affected version, steps to reproduce and the impact you
expect. We aim to acknowledge reports within five working days.

## Supported versions

Only the latest release receives fixes.

## Scope notes

awssso only talks to AWS IAM Identity Center (SSO) and GitHub's releases API. It stores
SSO tokens where the AWS CLI does (`~/.aws/sso/cache/`), writes profiles to
`~/.aws/config` (after backing it up), and adds one line to your shell rc file during
`setup-shell`. It never stores long-lived AWS credentials.
