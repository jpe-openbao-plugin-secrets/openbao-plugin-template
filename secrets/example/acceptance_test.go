// SPDX-License-Identifier: MPL-2.0

package example

import (
	"context"
	"errors"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/openbao/openbao/sdk/v2/logical"
)

// TestAcceptance issues and revokes one key at a real provider.
func TestAcceptance(t *testing.T) {
	if os.Getenv("BAO_ACC") != "1" {
		t.Skip("set BAO_ACC=1, EXAMPLE_ADDRESS and EXAMPLE_MANAGEMENT_KEY to run against a real provider")
	}
	ctx := context.Background()
	b := newBackend()
	if err := b.Setup(ctx, &logical.BackendConfig{
		System: &logical.StaticSystemView{DefaultLeaseTTLVal: time.Hour, MaxLeaseTTLVal: 24 * time.Hour},
	}); err != nil {
		t.Fatal(err)
	}
	storage := &logical.InmemStorage{}
	do := func(op logical.Operation, path string, data map[string]any) *logical.Response {
		t.Helper()
		resp, err := b.HandleRequest(ctx, &logical.Request{Operation: op, Path: path, Storage: storage, Data: data})
		if err == nil && resp != nil && resp.IsError() {
			err = resp.Error()
		}
		if err != nil {
			t.Fatalf("%s %s: %v", op, path, err)
		}
		return resp
	}
	do(logical.CreateOperation, "config", map[string]any{
		"address": os.Getenv("EXAMPLE_ADDRESS"), "ca_cert": os.Getenv("EXAMPLE_CA_CERT"), "management_key": os.Getenv("EXAMPLE_MANAGEMENT_KEY"),
	})
	do(logical.CreateOperation, "roles/acceptance", map[string]any{"scope": "read", "ttl": 600})
	issued := do(logical.ReadOperation, "creds/acceptance", nil)
	c, err := getConfig(ctx, storage)
	if err != nil {
		t.Fatal(err)
	}
	key, _ := issued.Data["key"].(string)
	if err := c.call(ctx, key, http.MethodGet, "/self", nil, nil); err != nil {
		t.Errorf("the issued key was refused: %v", err)
	}
	if _, err := b.HandleRequest(ctx, &logical.Request{Operation: logical.RevokeOperation, Storage: storage, Secret: issued.Secret}); err != nil {
		t.Fatalf("revoke: %v", err)
	}
	var status statusError
	if err := c.call(ctx, key, http.MethodGet, "/self", nil, nil); !errors.As(err, &status) || status.status != http.StatusUnauthorized {
		t.Fatalf("after the revoke the key answers: %v", err)
	}
}
