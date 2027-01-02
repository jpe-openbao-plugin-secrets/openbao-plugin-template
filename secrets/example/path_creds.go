// SPDX-License-Identifier: MPL-2.0

package example

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"time"

	"github.com/openbao/openbao/sdk/v2/framework"
	"github.com/openbao/openbao/sdk/v2/logical"
)

func (b *backend) pathCreds() *framework.Path {
	return &framework.Path{
		Pattern:         "creds/" + framework.GenericNameRegex("name"),
		HelpSynopsis:    "Make a new API key for a role.",
		HelpDescription: "Creates an API key at the provider for a stored role and requires a configured engine. The response contains the issued key and a lease that can revoke it.",
		DisplayAttrs:    &framework.DisplayAttributes{OperationPrefix: "example", OperationSuffix: "credentials"},
		Fields:          map[string]*framework.FieldSchema{"name": {Type: framework.TypeString, Description: "Name of the role"}},
		Operations: map[logical.Operation]framework.OperationHandler{
			logical.ReadOperation: &framework.PathOperation{
				Callback: b.credsRead,
				Summary:  "Issue a key for a role",
				Responses: map[int][]framework.Response{http.StatusOK: {{
					Description: "The issued API key and its revocation lease.",
					Fields: map[string]*framework.FieldSchema{
						"key": {Type: framework.TypeString, Description: "Issued API key", DisplayAttrs: &framework.DisplayAttributes{Sensitive: true}},
					},
				}}},
				// Only the active node can store what the provider hands out.
				ForwardPerformanceStandby:   true,
				ForwardPerformanceSecondary: true,
				DisplayAttrs:                &framework.DisplayAttributes{OperationPrefix: "example", OperationVerb: "issue", OperationSuffix: "credentials"},
			},
		},
	}
}

// secretKey has no Renew: the expiry at the provider is set when the key is made.
func (b *backend) secretKey() *framework.Secret {
	return &framework.Secret{
		Type:   "example_key",
		Fields: map[string]*framework.FieldSchema{"key": {Type: framework.TypeString, Description: "API key", DisplayAttrs: &framework.DisplayAttributes{Sensitive: true}}},
		Revoke: b.credsRevoke,
	}
}

type createRequest struct {
	Name         string `json:"name"`
	Scope        string `json:"scope,omitempty"`
	Manage       bool   `json:"manage,omitempty"`
	ExpiresAtUTC string `json:"expires_at,omitempty"`
}

type madeKey struct {
	ID  string `json:"id"`
	Key string `json:"key"`
}

func (b *backend) credsRead(ctx context.Context, req *logical.Request, d *framework.FieldData) (*logical.Response, error) {
	if resp := refuseUnknownFields(req, d); resp != nil {
		return resp, nil
	}
	name := d.Get("name").(string)
	r, err := getRole(ctx, req.Storage, name)
	if err != nil {
		return nil, err
	}
	if r == nil {
		return logical.ErrorResponse("unknown role %q", name), nil
	}
	c, err := getConfig(ctx, req.Storage)
	if err != nil {
		return nil, err
	}

	// A key that is made but never handed out, after a crash for example, ends by this expiry.
	ttl := min(r.TTL, b.System().MaxLeaseTTL())
	var made madeKey
	if err := c.call(ctx, c.ManagementKey, http.MethodPost, "/keys", createRequest{
		Name:         "openbao-" + name,
		Scope:        r.Scope,
		ExpiresAtUTC: time.Now().Add(ttl).UTC().Format(time.RFC3339),
	}, &made); err != nil {
		return nil, err
	}
	if made.Key == "" || !pathName(made.ID) {
		return nil, errors.New("the provider answered without a key")
	}

	resp := b.Secret("example_key").Response(
		map[string]any{"key": made.Key},
		map[string]any{"id": made.ID},
	)
	resp.Secret.TTL = ttl
	resp.Secret.MaxTTL = ttl
	return resp, nil
}

func (b *backend) credsRevoke(ctx context.Context, req *logical.Request, _ *framework.FieldData) (*logical.Response, error) {
	id, _ := req.Secret.InternalData["id"].(string)
	if !pathName(id) {
		return nil, errors.New("the lease holds no usable key id")
	}
	c, err := getConfig(ctx, req.Storage)
	if err != nil {
		return nil, err
	}
	err = c.call(ctx, c.ManagementKey, http.MethodDelete, "/keys/"+url.PathEscape(id), nil, nil)
	var status statusError
	if errors.As(err, &status) && status.status == http.StatusNotFound {
		return nil, nil // somebody deleted the key: the lease has nothing left to end
	}
	return nil, err
}
