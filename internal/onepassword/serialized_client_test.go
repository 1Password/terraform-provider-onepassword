package onepassword

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/1Password/terraform-provider-onepassword/v3/internal/onepassword/model"
)

const (
	testVaultA = "gs2jpwmahszwq25a7jiw45e4je"
	testVaultB = "rix6gwgpuyog4gqplegvrp3dbm"

	// How long a call that should not have to wait is given before the test fails.
	testTimeout = 5 * time.Second
)

// fakeClient routes every write through write and answers every read at once.
type fakeClient struct {
	Client
	write func(vaultUuid string) error
}

func (f *fakeClient) CreateItem(_ context.Context, item *model.Item, vaultUuid string) (*model.Item, error) {
	return item, f.write(vaultUuid)
}

func (f *fakeClient) UpdateItem(_ context.Context, item *model.Item, vaultUuid string) (*model.Item, error) {
	return item, f.write(vaultUuid)
}

func (f *fakeClient) DeleteItem(_ context.Context, _ *model.Item, vaultUuid string) error {
	return f.write(vaultUuid)
}

func (f *fakeClient) GetItem(_ context.Context, _, _ string) (*model.Item, error) {
	return &model.Item{}, nil
}

// holdVaultA returns a client with a write to testVaultA in flight, the number
// of writes that have reached the wrapped client, and a function that lets the
// held write finish and reports its error.
func holdVaultA(t *testing.T) (client Client, writes *atomic.Int32, release func() error) {
	t.Helper()

	writes = &atomic.Int32{}
	started := make(chan struct{}, 1)
	unblock := make(chan struct{})
	client = newSerializedClient(&fakeClient{write: func(vaultUuid string) error {
		if writes.Add(1) == 1 && vaultUuid == testVaultA {
			started <- struct{}{}
			<-unblock
		}
		return nil
	}})

	held := make(chan error, 1)
	go func() {
		_, err := client.CreateItem(context.Background(), &model.Item{}, testVaultA)
		held <- err
	}()
	<-started

	return client, writes, sync.OnceValue(func() error {
		close(unblock)
		return <-held
	})
}

func TestSerializedClientWritesToSameVaultDoNotOverlap(t *testing.T) {
	var inFlight, overlaps atomic.Int32
	client := newSerializedClient(&fakeClient{write: func(string) error {
		if inFlight.Add(1) > 1 {
			overlaps.Add(1)
		}
		time.Sleep(time.Millisecond)
		inFlight.Add(-1)
		return nil
	}})

	var wg sync.WaitGroup
	for i := range 30 {
		wg.Go(func() {
			var err error
			switch i % 3 {
			case 0:
				_, err = client.CreateItem(context.Background(), &model.Item{}, testVaultA)
			case 1:
				_, err = client.UpdateItem(context.Background(), &model.Item{}, testVaultA)
			default:
				err = client.DeleteItem(context.Background(), &model.Item{}, testVaultA)
			}
			if err != nil {
				t.Errorf("write failed: %s", err)
			}
		})
	}
	wg.Wait()

	if n := overlaps.Load(); n != 0 {
		t.Errorf("expected no overlapping writes to a vault, got %d", n)
	}
}

func TestSerializedClientDoesNotBlockOtherVaultsOrReads(t *testing.T) {
	client, _, release := holdVaultA(t)
	defer release()

	ctx, cancel := context.WithTimeout(context.Background(), testTimeout)
	defer cancel()

	if _, err := client.CreateItem(ctx, &model.Item{}, testVaultB); err != nil {
		t.Errorf("write to another vault was blocked: %s", err)
	}

	read := make(chan error, 1)
	go func() {
		_, err := client.GetItem(ctx, "item", testVaultA)
		read <- err
	}()
	select {
	case err := <-read:
		if err != nil {
			t.Errorf("read failed: %s", err)
		}
	case <-ctx.Done():
		t.Error("read from a vault that is being written to was blocked")
	}

	if err := release(); err != nil {
		t.Errorf("held write failed: %s", err)
	}
}

func TestSerializedClientStopsWaitingWhenContextIsDone(t *testing.T) {
	client, writes, release := holdVaultA(t)
	defer release()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := client.UpdateItem(ctx, &model.Item{}, testVaultA)
	if !errors.Is(err, context.Canceled) {
		t.Errorf("expected context.Canceled, got %v", err)
	}
	if n := writes.Load(); n != 1 {
		t.Errorf("expected the cancelled write not to reach the client, got %d writes", n)
	}

	if err := release(); err != nil {
		t.Errorf("held write failed: %s", err)
	}

	// The write that gave up must not have left the vault locked.
	ctx, cancel = context.WithTimeout(context.Background(), testTimeout)
	defer cancel()
	if err := client.DeleteItem(ctx, &model.Item{}, testVaultA); err != nil {
		t.Errorf("write after a cancelled one failed: %s", err)
	}
}

func TestSerializedClientReleasesVaultAfterFailedWrite(t *testing.T) {
	writeErr := errors.New("409 Conflict")
	client := newSerializedClient(&fakeClient{write: func(string) error {
		return writeErr
	}})

	ctx, cancel := context.WithTimeout(context.Background(), testTimeout)
	defer cancel()

	for range 2 {
		if _, err := client.CreateItem(ctx, &model.Item{}, testVaultA); !errors.Is(err, writeErr) {
			t.Errorf("expected the client's error, got %v", err)
		}
	}
}

func TestNewClientSerializesWrites(t *testing.T) {
	client, err := NewClient(context.Background(), ClientConfig{
		ConnectHost:       "http://localhost:8080",
		ConnectToken:      "test-token",
		ProviderUserAgent: "test/1.0.0",
	})
	if err != nil {
		t.Fatalf("unexpected error: %s", err)
	}
	if _, ok := client.(*serializedClient); !ok {
		t.Errorf("expected NewClient to return a client that serializes writes, got %T", client)
	}
}
