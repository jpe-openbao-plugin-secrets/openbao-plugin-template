// SPDX-License-Identifier: MPL-2.0

package example

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
)

const maxResponseBytes = 1 << 20

var httpClient = &http.Client{
	Timeout: 30 * time.Second,
	// A key goes to the configured address only: a redirect counts as an error.
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

// statusError names the call and the status only: an answer of the provider can hold a key.
type statusError struct {
	call   string
	status int
}

func (e statusError) Error() string {
	return fmt.Sprintf("the provider answered %s with status %d", e.call, e.status)
}

// client returns the shared HTTP client, or a copy that trusts only ca_cert.
func (c *config) client() (*http.Client, error) {
	if c.CACert == "" {
		return httpClient, nil
	}
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM([]byte(c.CACert)) {
		return nil, errors.New("ca_cert holds no certificate")
	}
	// The copy of the default transport keeps its proxy, its time limits and HTTP/2.
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.TLSClientConfig = &tls.Config{RootCAs: pool}
	// shortcut: one connection per call, keep one transport per configuration when the provider is called often.
	transport.DisableKeepAlives = true
	client := *httpClient
	client.Transport = transport
	return &client, nil
}

// call sends one request with key and decodes a good answer into out, unless out is nil.
func (c *config) call(ctx context.Context, key, method, path string, in, out any) error {
	client, err := c.client()
	if err != nil {
		return err
	}
	var body bytes.Buffer
	if in != nil {
		if err := json.NewEncoder(&body).Encode(in); err != nil {
			return err
		}
	}
	req, err := http.NewRequestWithContext(ctx, method, c.Address+path, &body)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+key)
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return statusError{call: method, status: resp.StatusCode}
	}
	answer, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes+1))
	if err != nil {
		return err
	}
	if len(answer) > maxResponseBytes {
		return errors.New("the provider's answer exceeds 1 MiB")
	}
	if out == nil {
		return nil
	}
	return json.NewDecoder(bytes.NewReader(answer)).Decode(out)
}
