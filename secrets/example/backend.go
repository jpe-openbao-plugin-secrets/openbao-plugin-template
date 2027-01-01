// SPDX-License-Identifier: MPL-2.0

// Package example is an OpenBao secrets engine that issues short-lived API keys of an example provider.
package example

import (
	"context"
	"slices"
	"strings"
	"sync"

	"github.com/openbao/openbao/sdk/v2/framework"
	"github.com/openbao/openbao/sdk/v2/logical"
)

// version is set by the release build.
var version string

type backend struct {
	*framework.Backend

	// configLock lets one change of the configuration end before the next one reads it.
	configLock sync.Mutex
	// roleLock lets one role write end before the next one reads: colliding transactions would fail.
	roleLock sync.Mutex
}

// Factory returns a configured instance of the engine.
func Factory(ctx context.Context, conf *logical.BackendConfig) (logical.Backend, error) {
	b := newBackend()
	if err := b.Setup(ctx, conf); err != nil {
		return nil, err
	}
	return b, nil
}

func newBackend() *backend {
	b := &backend{}
	b.Backend = &framework.Backend{
		BackendType:    logical.TypeLogical,
		Help:           "Issues short-lived API keys of an example provider.",
		RunningVersion: version,
		PathsSpecial:   &logical.Paths{SealWrapStorage: []string{configPath}},
		Paths:          []*framework.Path{b.pathConfig(), b.pathRotateRoot(), b.pathRoles(), b.pathRole(), b.pathCreds()},
		Secrets:        []*framework.Secret{b.secretKey()},
	}
	return b
}

// refuseUnknownFields gives an error response that names every field the path does not know, or nil.
func refuseUnknownFields(req *logical.Request, d *framework.FieldData) *logical.Response {
	var unknown []string
	for field := range req.Data {
		if d.Schema[field] == nil {
			unknown = append(unknown, field)
		}
	}
	if len(unknown) == 0 {
		return nil
	}
	slices.Sort(unknown)
	return logical.ErrorResponse("refused, unknown fields: %s", strings.Join(unknown, ", "))
}
