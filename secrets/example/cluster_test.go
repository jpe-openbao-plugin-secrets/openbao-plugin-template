// SPDX-License-Identifier: MPL-2.0

package example

import (
	"context"
	"crypto/sha256"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/openbao/openbao/api/v2"
)

// TestThreeNodes runs the built plugin in a raft cluster of three real OpenBao servers.
func TestThreeNodes(t *testing.T) {
	bao := os.Getenv("BAO_TEST_BINARY")
	if bao == "" {
		t.Skip("set BAO_TEST_BINARY to the bao program to run the engine on three nodes")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	must := func(what string, err error) {
		t.Helper()
		if err != nil {
			t.Fatalf("%s: %v", what, err)
		}
	}
	wait := func(what string, done func() bool) {
		t.Helper()
		for limit := time.Now().Add(30 * time.Second); !done(); time.Sleep(100 * time.Millisecond) {
			if time.Now().After(limit) {
				t.Fatalf("timed out waiting for %s", what)
			}
		}
	}
	address := func() string {
		t.Helper()
		listener, err := net.Listen("tcp", "127.0.0.1:0")
		must("free port", err)
		defer func() { _ = listener.Close() }()
		return listener.Addr().String()
	}

	dir, err := filepath.EvalSymlinks(t.TempDir())
	must("temporary folder", err)
	const plugin = "openbao-plugin-secrets-example"
	plugins := filepath.Join(dir, "plugins")
	must("plugin folder", os.Mkdir(plugins, 0o700))
	out, err := exec.CommandContext(ctx, "go", "build", "-o", filepath.Join(plugins, plugin), "./cmd").CombinedOutput()
	must("build the plugin: "+string(out), err)
	program, err := os.ReadFile(filepath.Join(plugins, plugin))
	must("read the plugin", err)

	// One file takes the output of all servers: a file needs no copying goroutine per server.
	logs, err := os.OpenFile(filepath.Join(dir, "servers.log"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	must("server log", err)
	t.Cleanup(func() { _ = logs.Close() })
	t.Cleanup(func() {
		if output, err := os.ReadFile(logs.Name()); t.Failed() && err == nil {
			t.Logf("server output:\n%s", output)
		}
	})

	clients := make([]*api.Client, 3)
	var unsealKey, rootToken string
	for i := range clients {
		node, apiAddress, clusterAddress := fmt.Sprintf("n%d", i+1), address(), address()
		must("raft folder", os.Mkdir(filepath.Join(dir, node), 0o700))
		configFile := filepath.Join(dir, node+".hcl")
		must("server configuration", os.WriteFile(configFile, fmt.Appendf(nil, `storage "raft" {
  path = %q
  node_id = %q
}
listener "tcp" {
  address = %q
  cluster_address = %q
  tls_disable = true
}
api_addr = %q
cluster_addr = %q
plugin_directory = %q
disable_mlock = true
`, filepath.Join(dir, node), node, apiAddress, clusterAddress, "http://"+apiAddress, "https://"+clusterAddress, plugins), 0o600))
		server := exec.CommandContext(ctx, bao, "server", "-config="+configFile)
		server.Env = []string{"PATH=" + os.Getenv("PATH"), "HOME=" + dir}
		server.Stdout, server.Stderr = logs, logs
		// An interrupt lets the server stop its plugin processes; after ten seconds it is killed.
		server.Cancel = func() error { return server.Process.Signal(os.Interrupt) }
		server.WaitDelay = 10 * time.Second
		must("start "+node, server.Start())
		t.Cleanup(func() { _ = server.Wait() })

		clients[i], err = api.NewClient(&api.Config{Address: "http://" + apiAddress, DisableEnvironment: true})
		must("client of "+node, err)
		wait(node+" to answer", func() bool {
			_, err := clients[i].Sys().HealthWithContext(ctx)
			return err == nil
		})
		if i == 0 {
			initialized, err := clients[i].Sys().InitWithContext(ctx, &api.InitRequest{SecretShares: 1, SecretThreshold: 1})
			must("initialize", err)
			unsealKey, rootToken = initialized.Keys[0], initialized.RootToken
		} else {
			wait(node+" to join", func() bool {
				_, err := clients[i].Sys().RaftJoinWithContext(ctx, &api.RaftJoinRequest{LeaderAPIAddr: clients[0].Address()})
				return err == nil
			})
		}
		_, err = clients[i].Sys().UnsealWithContext(ctx, unsealKey)
		must("unseal "+node, err)
		clients[i].SetToken(rootToken)
	}
	active := func() int {
		for i, client := range clients {
			if leader, err := client.Sys().LeaderWithContext(ctx); err == nil && leader.IsSelf {
				return i
			}
		}
		return -1
	}
	first := -1
	wait("three voters and an active node", func() bool {
		raft, err := clients[0].Logical().ReadWithContext(ctx, "sys/storage/raft/configuration")
		if err != nil || raft == nil {
			return false
		}
		configuration, _ := raft.Data["config"].(map[string]any)
		servers, _ := configuration["servers"].([]any)
		voters := 0
		for _, server := range servers {
			if server, _ := server.(map[string]any); server["voter"] == true {
				voters++
			}
		}
		first = active()
		return voters == 3 && first >= 0
	})

	fake, providerAddress, caCert := newStandin(t)
	must("register", clients[first].Sys().RegisterPluginWithContext(ctx, &api.RegisterPluginInput{
		Name: plugin, Type: api.PluginTypeSecrets, Command: plugin, SHA256: fmt.Sprintf("%x", sha256.Sum256(program)),
	}))
	must("mount", clients[first].Sys().MountWithContext(ctx, "k", &api.MountInput{Type: plugin}))
	_, err = clients[first].Logical().WriteWithContext(ctx, "k/config", map[string]any{
		"address": providerAddress, "ca_cert": caCert, "management_key": goodKey,
	})
	must("configuration", err)
	_, err = clients[first].Logical().WriteWithContext(ctx, "k/roles/t", map[string]any{"scope": "read"})
	must("role", err)

	// A standby node answers reads itself once it has the mount.
	standby := clients[(first+1)%3]
	wait("the standby node to know the role", func() bool {
		role, err := standby.Logical().ReadWithContext(ctx, "k/roles/t")
		return err == nil && role != nil
	})
	lease, err := standby.Logical().ReadWithContext(ctx, "k/creds/t")
	must("key through a standby node", err)
	if lease == nil || fake.issued() != 1 || active() != first {
		t.Fatalf("a read through a standby node gave a lease: %t, made %d keys, and the active node stayed: %t",
			lease != nil, fake.issued(), active() == first)
	}
	must("step down", clients[first].Sys().StepDownWithContext(ctx))
	next := -1
	wait("another active node", func() bool {
		next = active()
		return next >= 0 && next != first
	})
	must("revoke on the new active node", clients[next].Sys().RevokeWithContext(ctx, lease.LeaseID))
	if fake.issued() != 0 {
		t.Fatalf("after the revoke the provider holds %d keys", fake.issued())
	}
	// The new active node holds the configuration and the role: it hands out a key itself.
	if _, err := clients[next].Logical().ReadWithContext(ctx, "k/creds/t"); err != nil || fake.issued() != 1 {
		t.Fatalf("a key from the new active node: %v, the provider holds %d keys", err, fake.issued())
	}
}
