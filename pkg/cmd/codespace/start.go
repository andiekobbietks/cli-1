package codespace

import (
	"context"
	"errors"
	"fmt"

	"github.com/cli/cli/v2/internal/codespaces/api"
	"github.com/cli/cli/v2/pkg/cmdutil"
	"github.com/spf13/cobra"
)

type startOptions struct {
	selector *CodespaceSelector
}

func newStartCmd(app *App) *cobra.Command {
	opts := &startOptions{}

	startCmd := &cobra.Command{
		Use:   "start",
		Short: "Start a codespace",
		Args:  noArgsConstraint,
		RunE: func(cmd *cobra.Command, args []string) error {
			return app.StartCodespace(cmd.Context(), opts)
		},
	}
	opts.selector = AddCodespaceSelector(startCmd, app.apiClient)

	return startCmd
}

func (a *App) StartCodespace(ctx context.Context, opts *startOptions) error {
	codespaceName := opts.selector.codespaceName

	if codespaceName == "" {
		var codespaces []*api.Codespace
		err := a.RunWithProgress("Fetching codespaces", func() (err error) {
			codespaces, err = a.apiClient.ListCodespaces(ctx, api.ListCodespacesOptions{
				RepoName: opts.selector.repoName,
			})
			return
		})
		if err != nil {
			return fmt.Errorf("failed to list codespaces: %w", err)
		}

		var stoppedCodespaces []*api.Codespace
		for _, c := range codespaces {
			cs := codespace{c}
			if !cs.running() {
				stoppedCodespaces = append(stoppedCodespaces, c)
			}
		}
		if len(stoppedCodespaces) == 0 {
			return errors.New("no stopped codespaces")
		}

		skipPromptForSingleOption := opts.selector.repoName != ""
		codespace, err := chooseCodespaceFromList(ctx, stoppedCodespaces, false, skipPromptForSingleOption)
		if err != nil {
			return fmt.Errorf("failed to choose codespace: %w", err)
		}
		codespaceName = codespace.Name
	} else {
		var c *api.Codespace
		err := a.RunWithProgress("Fetching codespace", func() (err error) {
			c, err = a.apiClient.GetCodespace(ctx, codespaceName, false)
			return
		})
		if err != nil {
			return fmt.Errorf("failed to get codespace: %q: %w", codespaceName, err)
		}

		cs := codespace{c}
		if cs.running() {
			return fmt.Errorf("codespace %q is already running", codespaceName)
		}
	}

	err := a.RunWithProgress("Starting codespace", func() (err error) {
		err = a.apiClient.StartCodespace(ctx, codespaceName)
		return
	})
	if err != nil {
		return fmt.Errorf("failed to start codespace: %w", err)
	}

	return nil
}
