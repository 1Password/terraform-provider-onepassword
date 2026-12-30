package sdk

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	sdk "github.com/1password/onepassword-sdk-go"

	"github.com/1Password/terraform-provider-onepassword/v3/internal/onepassword/model"
)

const (
	testVaultID = "gs2jpwmahszwq25a7jiw45e4je"
	testItemID  = "rix6gwgpuyog4gqplegvrp3dbm"
)

// fakeItemsAPI records delete and archive calls. Any other call panics.
type fakeItemsAPI struct {
	sdk.ItemsAPI
	calls []string
	err   error
}

func (f *fakeItemsAPI) Delete(_ context.Context, vaultID string, itemID string) error {
	f.calls = append(f.calls, "delete "+vaultID+"/"+itemID)
	return f.err
}

func (f *fakeItemsAPI) Archive(_ context.Context, vaultID string, itemID string) error {
	f.calls = append(f.calls, "archive "+vaultID+"/"+itemID)
	return f.err
}

func TestDeleteItem(t *testing.T) {
	errDenied := errors.New("permission denied")

	tests := map[string]struct {
		archiveOnDestroy bool
		err              error
		wantCall         string
		wantErr          string
	}{
		"should delete by default": {
			wantCall: "delete",
		},
		"should archive when archive on destroy is set": {
			archiveOnDestroy: true,
			wantCall:         "archive",
		},
		"should report a delete error": {
			err:      errDenied,
			wantCall: "delete",
			wantErr:  "failed to delete item",
		},
		"should report an archive error without deleting": {
			archiveOnDestroy: true,
			err:              errDenied,
			wantCall:         "archive",
			wantErr:          "failed to archive item",
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			items := &fakeItemsAPI{err: tt.err}
			client := &Client{
				sdkClient: &sdk.Client{ItemsAPI: items},
				config:    SDKConfig{ArchiveOnDestroy: tt.archiveOnDestroy},
			}

			err := client.DeleteItem(context.Background(), &model.Item{ID: testItemID}, testVaultID)

			if want := []string{tt.wantCall + " " + testVaultID + "/" + testItemID}; !slices.Equal(items.calls, want) {
				t.Errorf("got calls %q, want %q", items.calls, want)
			}
			if !errors.Is(err, tt.err) {
				t.Errorf("got error %v, want %v", err, tt.err)
			}
			if tt.wantErr != "" && (err == nil || !strings.Contains(err.Error(), tt.wantErr)) {
				t.Errorf("got error %v, want it to contain %q", err, tt.wantErr)
			}
		})
	}
}
