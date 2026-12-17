package onepassword

import (
	"context"
	"fmt"
	"sync"

	"github.com/1Password/terraform-provider-onepassword/v3/internal/onepassword/model"
)

// serializedClient wraps a Client so that at most one write to a given vault
// is in flight at a time. Reads, and writes to other vaults, are not held up.
//
// 1Password answers a write that overlaps another write to the same vault with
// 409 Conflict. Terraform applies ten resources at a time by default, so items
// that share a vault race each other, and every lost race is a wasted request
// that has to be retried. Queueing the writes here means the provider no
// longer conflicts with itself.
//
// The wrapped clients still retry on conflict, because a writer outside this
// process can collide with us at any time.
type serializedClient struct {
	Client

	mu     sync.Mutex
	vaults map[string]chan struct{}
}

func newSerializedClient(client Client) *serializedClient {
	return &serializedClient{
		Client: client,
		vaults: make(map[string]chan struct{}),
	}
}

func (c *serializedClient) CreateItem(ctx context.Context, item *model.Item, vaultUuid string) (*model.Item, error) {
	unlock, err := c.lockVault(ctx, vaultUuid)
	if err != nil {
		return nil, err
	}
	defer unlock()

	return c.Client.CreateItem(ctx, item, vaultUuid)
}

func (c *serializedClient) UpdateItem(ctx context.Context, item *model.Item, vaultUuid string) (*model.Item, error) {
	unlock, err := c.lockVault(ctx, vaultUuid)
	if err != nil {
		return nil, err
	}
	defer unlock()

	return c.Client.UpdateItem(ctx, item, vaultUuid)
}

func (c *serializedClient) DeleteItem(ctx context.Context, item *model.Item, vaultUuid string) error {
	unlock, err := c.lockVault(ctx, vaultUuid)
	if err != nil {
		return err
	}
	defer unlock()

	return c.Client.DeleteItem(ctx, item, vaultUuid)
}

// lockVault waits for its turn to write to the vault and returns the function
// that ends the turn. It gives up when ctx is done, so a cancelled apply does
// not sit in the queue.
//
// The vault is identified by the string the caller passes, which for the item
// resource is always the vault UUID: its vault attribute is written back to
// state from the UUID 1Password reports, so no other spelling survives an apply.
func (c *serializedClient) lockVault(ctx context.Context, vaultUuid string) (unlock func(), err error) {
	c.mu.Lock()
	lock, ok := c.vaults[vaultUuid]
	if !ok {
		lock = make(chan struct{}, 1)
		c.vaults[vaultUuid] = lock
	}
	c.mu.Unlock()

	select {
	case lock <- struct{}{}:
		return func() { <-lock }, nil
	case <-ctx.Done():
		return nil, fmt.Errorf("gave up waiting to write to vault %q: %w", vaultUuid, ctx.Err())
	}
}
