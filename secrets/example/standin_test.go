// SPDX-License-Identifier: MPL-2.0

package example

import (
	"encoding/json"
	"encoding/pem"
	"fmt"
	"maps"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

const goodKey, otherKey = "management-one", "management-two"

// standin answers the three calls of the example provider and keeps its keys in memory.
type standin struct {
	sync.Mutex
	managers   map[string]string        // management key -> its id
	keys       map[string]createRequest // id -> issued key
	made       int
	answer     int // when set, the status of every call, with a body that holds a secret
	answerBody string
	delay      time.Duration
}

// newStandin starts the stand-in with TLS and returns it with its address and its certificate.
func newStandin(t *testing.T) (*standin, string, string) {
	t.Helper()
	f := &standin{managers: map[string]string{goodKey: "root-1", otherKey: "root-2"}, keys: map[string]createRequest{}}
	server := httptest.NewTLSServer(f)
	t.Cleanup(server.Close)
	return f, server.URL, string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: server.Certificate().Raw}))
}

func (f *standin) issued() int {
	f.Lock()
	defer f.Unlock()
	return len(f.keys)
}

func (f *standin) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.Lock()
	delay := f.delay
	f.Unlock()
	if delay > 0 {
		time.Sleep(delay)
	}
	f.Lock()
	defer f.Unlock()
	auth := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	managerID, manager := f.managers[auth]
	switch {
	case f.answer != 0:
		w.WriteHeader(f.answer)
		if f.answerBody != "" {
			_, _ = fmt.Fprint(w, f.answerBody)
		} else {
			_, _ = fmt.Fprint(w, `{"key":"leaked-management-key"}`)
		}
	case auth == "inference-key" && r.URL.Path == "/self":
		_, _ = fmt.Fprint(w, `{"id":"key-0","manage":false}`)
	case !manager:
		w.WriteHeader(http.StatusUnauthorized)
	case r.URL.Path == "/self":
		_, _ = fmt.Fprintf(w, `{"id":%q,"manage":true}`, managerID)
	case r.Method == http.MethodPost && r.URL.Path == "/keys":
		var in createRequest
		_ = json.NewDecoder(r.Body).Decode(&in)
		f.made++
		id, key := fmt.Sprintf("id-%d", f.made), fmt.Sprintf("api-key-%d", f.made)
		if in.Manage {
			f.managers[key] = id
		} else {
			f.keys[id] = in
		}
		w.WriteHeader(http.StatusCreated)
		_, _ = fmt.Fprintf(w, `{"id":%q,"key":%q}`, id, key)
	case r.Method == http.MethodDelete:
		id, before := strings.TrimPrefix(r.URL.Path, "/keys/"), len(f.keys)+len(f.managers)
		delete(f.keys, id)
		maps.DeleteFunc(f.managers, func(_, managerID string) bool { return managerID == id })
		if len(f.keys)+len(f.managers) == before {
			w.WriteHeader(http.StatusNotFound)
		}
	default:
		w.WriteHeader(http.StatusNotFound)
	}
}
