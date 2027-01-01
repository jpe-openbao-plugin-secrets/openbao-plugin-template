// SPDX-License-Identifier: MPL-2.0

package example

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/openbao/openbao/sdk/v2/framework"
	"github.com/openbao/openbao/sdk/v2/logical"
)

const rolePrefix = "roles/"

type role struct {
	TTL   time.Duration `json:"ttl"`
	Scope string        `json:"scope"`
}

func (b *backend) pathRoles() *framework.Path {
	return &framework.Path{
		Pattern:         rolePrefix + "?$",
		HelpSynopsis:    "List the roles.",
		HelpDescription: "Lists stored role names. Use after and limit to page the results; the response contains the matching names.",
		DisplayAttrs:    &framework.DisplayAttributes{OperationPrefix: "example", OperationSuffix: "roles"},
		Fields: map[string]*framework.FieldSchema{
			"after": {Type: framework.TypeString, Description: "Name after which the list starts"},
			"limit": {Type: framework.TypeInt, Description: "How many names at most, all if not set"},
		},
		Operations: map[logical.Operation]framework.OperationHandler{
			logical.ListOperation: &framework.PathOperation{
				Callback: b.roleList,
				Summary:  "List role names",
				Responses: map[int][]framework.Response{http.StatusOK: {{
					Description: "The role names on this page.",
					Fields: map[string]*framework.FieldSchema{
						"keys": {Type: framework.TypeStringSlice, Description: "Role names"},
					},
				}}},
				DisplayAttrs: &framework.DisplayAttributes{OperationPrefix: "example", OperationVerb: "list", OperationSuffix: "roles"},
			},
		},
	}
}

func (b *backend) pathRole() *framework.Path {
	return &framework.Path{
		Pattern:         rolePrefix + framework.GenericNameRegex("name"),
		HelpSynopsis:    "Set what the keys of a role may do and how long they live.",
		HelpDescription: "Stores a role's scope and key lifetime. A write requires scope and may include ttl; a write without ttl keeps the stored one. Reads return both values.",
		DisplayAttrs:    &framework.DisplayAttributes{OperationPrefix: "example", OperationSuffix: "role"},
		Fields: map[string]*framework.FieldSchema{
			"name": {Type: framework.TypeString, Description: "Name of the role"},
			"ttl": {
				Type:        framework.TypeDurationSecond,
				Description: "Life of a key. The mount's maximum lease time caps it when a key is issued.",
				Default:     3600,
			},
			"scope": {
				Type:        framework.TypeString,
				Description: "What one key may do at the provider",
				Required:    true,
			},
		},
		Operations: map[logical.Operation]framework.OperationHandler{
			logical.ReadOperation: &framework.PathOperation{
				Callback: b.roleRead,
				Summary:  "Read role settings",
				Responses: map[int][]framework.Response{http.StatusOK: {{
					Description: "The role's lifetime and scope.",
					Fields: map[string]*framework.FieldSchema{
						"ttl":   {Type: framework.TypeInt64, Description: "Life of a key, in seconds"},
						"scope": {Type: framework.TypeString, Description: "What one key may do at the provider"},
					},
				}}, http.StatusNoContent: {{Description: "The role does not exist."}}},
				DisplayAttrs: &framework.DisplayAttributes{OperationPrefix: "example", OperationVerb: "read", OperationSuffix: "role"},
			},
			logical.CreateOperation: &framework.PathOperation{
				Callback: b.roleWrite,
				Summary:  "Create role settings",
				Responses: map[int][]framework.Response{http.StatusNoContent: {{
					Description: "The role was stored.",
				}}},
				ForwardPerformanceStandby:   true,
				ForwardPerformanceSecondary: true,
				DisplayAttrs:                &framework.DisplayAttributes{OperationPrefix: "example", OperationVerb: "create", OperationSuffix: "role"},
			},
			logical.UpdateOperation: &framework.PathOperation{
				Callback: b.roleWrite,
				Summary:  "Update role settings",
				Responses: map[int][]framework.Response{http.StatusNoContent: {{
					Description: "The role was stored.",
				}}},
				ForwardPerformanceStandby:   true,
				ForwardPerformanceSecondary: true,
				DisplayAttrs:                &framework.DisplayAttributes{OperationPrefix: "example", OperationVerb: "update", OperationSuffix: "role"},
			},
			logical.DeleteOperation: &framework.PathOperation{
				Callback: b.roleDelete,
				Summary:  "Delete role settings",
				Responses: map[int][]framework.Response{http.StatusNoContent: {{
					Description: "The role was deleted.",
				}}},
				ForwardPerformanceStandby:   true,
				ForwardPerformanceSecondary: true,
				DisplayAttrs:                &framework.DisplayAttributes{OperationPrefix: "example", OperationVerb: "delete", OperationSuffix: "role"},
			},
		},
		ExistenceCheck: func(ctx context.Context, req *logical.Request, d *framework.FieldData) (bool, error) {
			r, err := getRole(ctx, req.Storage, d.Get("name").(string))
			return r != nil, err
		},
	}
}

func (b *backend) roleList(ctx context.Context, req *logical.Request, d *framework.FieldData) (*logical.Response, error) {
	if resp := refuseUnknownFields(req, d); resp != nil {
		return resp, nil
	}
	after := d.Get("after").(string)
	limit := d.Get("limit").(int)
	if limit <= 0 {
		limit = -1
	}
	names, err := req.Storage.ListPage(ctx, rolePrefix, after, limit)
	if err != nil {
		return nil, err
	}
	return logical.ListResponse(names), nil
}

func (b *backend) roleRead(ctx context.Context, req *logical.Request, d *framework.FieldData) (*logical.Response, error) {
	r, err := getRole(ctx, req.Storage, d.Get("name").(string))
	if err != nil || r == nil {
		return nil, err
	}
	return &logical.Response{Data: map[string]any{"ttl": int64(r.TTL.Seconds()), "scope": r.Scope}}, nil
}

func (b *backend) roleWrite(ctx context.Context, req *logical.Request, d *framework.FieldData) (*logical.Response, error) {
	if resp := refuseUnknownFields(req, d); resp != nil {
		return resp, nil
	}
	scope := strings.TrimSpace(d.Get("scope").(string))
	if scope == "" {
		return logical.ErrorResponse("scope is required"), nil
	}
	name := d.Get("name").(string)
	ttl, ttlGiven := d.GetOk("ttl")
	invalidTTL := false
	b.roleLock.Lock()
	defer b.roleLock.Unlock()
	err := logical.WithTransaction(ctx, req.Storage, func(s logical.Storage) error {
		r := role{TTL: time.Duration(d.Get("ttl").(int)) * time.Second, Scope: scope}
		if ttlGiven {
			r.TTL = time.Duration(ttl.(int)) * time.Second
		} else {
			old, err := getRole(ctx, s, name)
			if err != nil {
				return err
			}
			if old != nil {
				r.TTL = old.TTL
			}
		}
		if r.TTL <= 0 {
			invalidTTL = true
			return nil
		}
		entry, err := logical.StorageEntryJSON(rolePrefix+name, r)
		if err != nil {
			return err
		}
		return s.Put(ctx, entry)
	})
	if err != nil {
		return nil, err
	}
	if invalidTTL {
		return logical.ErrorResponse("ttl must be at least 1 second"), nil
	}
	return nil, nil
}

func (b *backend) roleDelete(ctx context.Context, req *logical.Request, d *framework.FieldData) (*logical.Response, error) {
	return nil, req.Storage.Delete(ctx, rolePrefix+d.Get("name").(string))
}

func getRole(ctx context.Context, s logical.Storage, name string) (*role, error) {
	entry, err := s.Get(ctx, rolePrefix+name)
	if err != nil || entry == nil {
		return nil, err
	}
	r := new(role)
	return r, entry.DecodeJSON(r)
}
