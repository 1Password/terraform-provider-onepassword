package onepassword

import (
	"context"
	"errors"

	"github.com/1Password/terraform-provider-onepassword/v3/internal/onepassword/connect"
	"github.com/1Password/terraform-provider-onepassword/v3/internal/onepassword/model"
	"github.com/1Password/terraform-provider-onepassword/v3/internal/onepassword/sdk"
)

// Client is a subset of connect.Client with context added.
type Client interface {
	GetVault(ctx context.Context, uuid string) (*model.Vault, error)
	GetVaultsByTitle(ctx context.Context, title string) ([]model.Vault, error)
	GetItem(ctx context.Context, itemUuid, vaultUuid string) (*model.Item, error)
	GetItemByTitle(ctx context.Context, title string, vaultUuid string) (*model.Item, error)
	CreateItem(ctx context.Context, item *model.Item, vaultUuid string) (*model.Item, error)
	UpdateItem(ctx context.Context, item *model.Item, vaultUuid string) (*model.Item, error)
	DeleteItem(ctx context.Context, item *model.Item, vaultUuid string) error
	GetFileContent(ctx context.Context, file *model.ItemFile, itemUUid, vaultUuid string) ([]byte, error)
	// GetEnvironmentSecrets reads secrets from a 1Password Environment. Only supported when using the 1Password SDK (service account or desktop app); not supported with 1Password Connect.
	GetEnvironmentSecrets(ctx context.Context, environmentID string) ([]model.EnvironmentSecret, error)
}

type ClientConfig struct {
	ConnectHost         string
	ConnectToken        string
	ServiceAccountToken string
	Account             string
	ArchiveOnDestroy    bool
	ProviderUserAgent   string
}

func NewClient(ctx context.Context, config ClientConfig) (Client, error) {
	if config.ServiceAccountToken != "" || config.Account != "" {
		client, err := sdk.NewClient(ctx, sdk.SDKConfig{
			ProviderUserAgent:   config.ProviderUserAgent,
			ServiceAccountToken: config.ServiceAccountToken,
			Account:             config.Account,
			ArchiveOnDestroy:    config.ArchiveOnDestroy,
		})
		if err != nil {
			return nil, err
		}
		return newSerializedClient(client), nil
	} else if config.ConnectHost != "" && config.ConnectToken != "" {
		return newSerializedClient(connect.NewClient(config.ConnectHost, config.ConnectToken, connect.Config{
			ProviderUserAgent: config.ProviderUserAgent,
		})), nil
	}
	return nil, errors.New("Invalid provider configuration. Either Connect credentials (\"connect_token\" and \"connect_url\") or Service Account (\"service_account_token\") or \"account\"  should be set.")
}
