// SPDX-License-Identifier: MPL-2.0

package example

import (
	"context"
	"fmt"
	"net/http"
	"net/url"

	"github.com/openbao/openbao/sdk/v2/framework"
	"github.com/openbao/openbao/sdk/v2/logical"
)

func (b *backend) pathRotateRoot() *framework.Path {
	return &framework.Path{
		Pattern:         configPath + "/rotate-root",
		HelpSynopsis:    "Replace the management key with a new one that only the engine knows.",
		HelpDescription: "Makes a new management key at the provider, stores it, and then deletes the old one. It takes no fields and requires a configured engine.",
		DisplayAttrs:    &framework.DisplayAttributes{OperationPrefix: "example", OperationSuffix: "root"},
		Operations: map[logical.Operation]framework.OperationHandler{
			logical.UpdateOperation: &framework.PathOperation{
				Callback: b.rotateRoot,
				Summary:  "Rotate the management key",
				Responses: map[int][]framework.Response{http.StatusNoContent: {{
					Description: "The management key was replaced.",
				}}},
				ForwardPerformanceStandby:   true,
				ForwardPerformanceSecondary: true,
				DisplayAttrs:                &framework.DisplayAttributes{OperationPrefix: "example", OperationVerb: "rotate", OperationSuffix: "root"},
			},
		},
	}
}

func (b *backend) rotateRoot(ctx context.Context, req *logical.Request, d *framework.FieldData) (*logical.Response, error) {
	if resp := refuseUnknownFields(req, d); resp != nil {
		return resp, nil
	}
	b.configLock.Lock()
	defer b.configLock.Unlock()
	c, err := getConfig(ctx, req.Storage)
	if err != nil {
		return nil, err
	}
	var made madeKey
	if err := c.call(ctx, c.ManagementKey, http.MethodPost, "/keys", createRequest{Name: "openbao-management", Manage: true}, &made); err != nil {
		return nil, err
	}
	if made.Key == "" || !pathName(made.ID) {
		return nil, fmt.Errorf("the provider answered without a key or its id; a new management key %q can stay at the provider", made.ID)
	}
	// The new key is stored before the old one goes: a failure in between leaves a key that works.
	oldID := c.ManagementID
	c.ManagementKey, c.ManagementID = made.Key, made.ID
	if err := putConfig(ctx, req.Storage, c); err != nil {
		return nil, fmt.Errorf("the new management key %s is not stored and stays at the provider: %w", made.ID, err)
	}
	if err := c.call(ctx, c.ManagementKey, http.MethodDelete, "/keys/"+url.PathEscape(oldID), nil, nil); err != nil {
		return nil, fmt.Errorf("rotated, but the old management key %s stays at the provider: %w", oldID, err)
	}
	return nil, nil
}
