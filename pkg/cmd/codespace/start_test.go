package codespace

import (
	"context"
	"fmt"
	"testing"

	"github.com/cli/cli/v2/internal/codespaces/api"
	"github.com/cli/cli/v2/pkg/iostreams"
	"github.com/stretchr/testify/assert"
)

func TestApp_StartCodespace(t *testing.T) {
	type fields struct {
		apiClient apiClient
	}
	tests := []struct {
		name    string
		fields  fields
		opts    *startOptions
		wantErr bool
	}{
		{
			name: "Start a stopped codespace",
			opts: &startOptions{
				selector: &CodespaceSelector{codespaceName: "test-codespace"},
			},
			fields: fields{
				apiClient: &apiClientMock{
					GetCodespaceFunc: func(ctx context.Context, name string, includeConnection bool) (*api.Codespace, error) {
						if name != "test-codespace" {
							return nil, fmt.Errorf("got codespace name %s, wanted %s", name, "test-codespace")
						}
						return &api.Codespace{
							State: api.CodespaceStateShutdown,
						}, nil
					},
					StartCodespaceFunc: func(ctx context.Context, name string) error {
						if name != "test-codespace" {
							return fmt.Errorf("got codespace name %s, wanted %s", name, "test-codespace")
						}
						return nil
					},
				},
			},
		},
		{
			name: "Already running codespace",
			opts: &startOptions{
				selector: &CodespaceSelector{codespaceName: "test-codespace"},
			},
			fields: fields{
				apiClient: &apiClientMock{
					GetCodespaceFunc: func(ctx context.Context, name string, includeConnection bool) (*api.Codespace, error) {
						return &api.Codespace{
							State: api.CodespaceStateAvailable,
						}, nil
					},
					StartCodespaceFunc: func(ctx context.Context, name string) error {
						return fmt.Errorf("should not have been called")
					},
				},
			},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ios, _, _, _ := iostreams.Test()
			a := &App{
				io:        ios,
				apiClient: tt.fields.apiClient,
			}
			err := a.StartCodespace(context.Background(), tt.opts)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
