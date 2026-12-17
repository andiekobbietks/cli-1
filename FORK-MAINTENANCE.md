# Fork maintenance (cli-1)

This fork tracks `cli/cli` (upstream) with a small local patch set.

## Lock-step rule

- Keep `trunk` synced with `upstream/trunk` (see `.github/workflows/fork-sync.yml`).
- Put local changes on small branches, rebase/merge onto synced `trunk`.
- Prefer upstream-first: if a local change is generally useful, open an upstream PR.

## Local patch set

- `codespace start` command (`pkg/cmd/codespace/start.go`, `start_test.go`, wired in `root.go`). Uses existing API method `StartCodespace`.

## Supply-chain guard (practical)

- Pin GitHub Actions by full commit SHA (not floating tags).
- Keep workflow permissions minimal (`contents: read` unless sync needs write).
- Run dependency review on PRs and `govulncheck` on Go code (existing upstream workflows + fork guard).
- Run gitleaks, actionlint and zizmor via `.github/workflows/fork-security-scan.yml`.
- Do not import unrelated third-party code into this Go module to "add security". Review first.

## Branch protection evidence (measured)

- 2026-12-17: `gh api repos/andiekobbietks/cli-1/branches/trunk/protection` returned HTTP 404 "Branch not protected". No branch protection rule was active at the time of that check.

## Security review references (forked)

- Cloudflare: https://github.com/andiekobbietks/security-audit-skill (fork of cloudflare/security-audit-skill) - use for structured security audit/review process.
- OWASP: https://github.com/andiekobbietks/cve-lite-cli (fork of OWASP/cve-lite-cli) - use for dependency/CVE scanning workflow.

Use these as review tools/process references, not as runtime dependencies of `gh`.
