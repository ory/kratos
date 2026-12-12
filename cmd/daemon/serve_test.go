// Copyright © 2026 Ory Corp
// SPDX-License-Identifier: Apache-2.0

package daemon

import (
	"fmt"
	"io"
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/phayes/freeport"
	"github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/sync/errgroup"

	"github.com/ory/x/configx"

	"github.com/ory/kratos/pkg"
)

func TestMetricsRouterPaths(t *testing.T) {
	// TODO refactor this test to be parallelizable once we rewrite the server setup to be properly testable
	ports, err := freeport.GetFreePorts(2)
	require.NoError(t, err)
	adminPort, publicPort := ports[0], ports[1]
	cmd := &cobra.Command{}
	cmd.Flags().Bool("sqa-opt-out", true, "")
	_, reg := pkg.NewFastRegistryWithMocks(t, configx.WithValues(map[string]any{
		"serve.admin.port":  adminPort,
		"serve.public.port": publicPort,
	}))

	startAdmin, err := serveAdmin(t.Context(), reg, cmd)
	require.NoError(t, err)
	startPublic, err := servePublic(t.Context(), reg, cmd)
	require.NoError(t, err)
	eg, _ := errgroup.WithContext(t.Context())
	eg.Go(startAdmin)
	eg.Go(startPublic)

	transport := http.DefaultTransport.(*http.Transport).Clone()
	t.Cleanup(transport.CloseIdleConnections)
	client := &http.Client{Transport: transport}

	require.EventuallyWithT(t, func(t *assert.CollectT) {
		resp, err := client.Get(fmt.Sprintf("http://127.0.0.1:%d/health/ready", publicPort))
		require.NoError(t, err)
		body, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		assert.Equalf(t, http.StatusOK, resp.StatusCode, "%s", body)
	}, 2*time.Second, 10*time.Millisecond)

	// Make some requests that should be recorded in the metrics
	req, _ := http.NewRequest(http.MethodDelete, fmt.Sprintf("http://127.0.0.1:%d/sessions/session-id", publicPort), nil)
	resp, err := client.Do(req)
	require.NoError(t, err)
	require.Equal(t, http.StatusUnauthorized, resp.StatusCode)
	resp, err = client.Get(fmt.Sprintf("http://127.0.0.1:%d/admin/identities/8e5f29ec-db29-4e56-8517-75f7d4e2f1bc/sessions", adminPort))
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, resp.StatusCode)

	assert.EventuallyWithT(t, func(t *assert.CollectT) {
		res, err := client.Get(fmt.Sprintf("http://127.0.0.1:%d/admin/metrics/prometheus", adminPort))
		require.NoError(t, err)
		require.EqualValues(t, http.StatusOK, res.StatusCode)
		respBody, err := io.ReadAll(res.Body)
		body := string(respBody)

		require.NoError(t, err)
		assert.Contains(t, body, `endpoint="/sessions/{param}"`)
		assert.Contains(t, body, `endpoint="/admin/identities/{param}/sessions"`)
	}, 5*time.Second, 100*time.Millisecond)
}

// captureHook records log entries so tests can assert on emitted messages.
type captureHook struct {
	mu      sync.Mutex
	entries []logrus.Entry
}

func (h *captureHook) Levels() []logrus.Level { return logrus.AllLevels }

func (h *captureHook) Fire(e *logrus.Entry) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.entries = append(h.entries, *e)
	return nil
}

// completedRequestPaths returns the request paths of all "completed handling request"
// log entries recorded so far.
func (h *captureHook) completedRequestPaths() []string {
	h.mu.Lock()
	defer h.mu.Unlock()
	paths := make([]string, 0, len(h.entries))
	for i := range h.entries {
		e := &h.entries[i]
		if e.Message != "completed handling request" {
			continue
		}
		req, ok := e.Data["http_request"].(map[string]any)
		if !ok {
			continue
		}
		if p, ok := req["path"].(string); ok {
			paths = append(paths, p)
		}
	}
	return paths
}

func TestAdminRequestLogDisableHealth(t *testing.T) {
	// TODO refactor this test to be parallelizable once we rewrite the server setup to be properly testable
	ports, err := freeport.GetFreePorts(2)
	require.NoError(t, err)
	adminPort, publicPort := ports[0], ports[1]
	cmd := &cobra.Command{}
	cmd.Flags().Bool("sqa-opt-out", true, "")
	_, reg := pkg.NewFastRegistryWithMocks(t, configx.WithValues(map[string]any{
		"serve.admin.port":                           adminPort,
		"serve.public.port":                          publicPort,
		"serve.admin.request_log.disable_for_health": true,
	}))

	logger := reg.Logger().Logrus()
	logger.SetLevel(logrus.InfoLevel)
	hook := &captureHook{}
	logger.AddHook(hook)

	startAdmin, err := serveAdmin(t.Context(), reg, cmd)
	require.NoError(t, err)
	eg, _ := errgroup.WithContext(t.Context())
	eg.Go(startAdmin)

	transport := http.DefaultTransport.(*http.Transport).Clone()
	t.Cleanup(transport.CloseIdleConnections)
	client := &http.Client{Transport: transport}

	// Readiness polling already hits a silenced endpoint and must not produce log entries.
	require.EventuallyWithT(t, func(t *assert.CollectT) {
		resp, err := client.Get(fmt.Sprintf("http://127.0.0.1:%d/health/ready", adminPort))
		require.NoError(t, err)
		body, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		assert.Equalf(t, http.StatusOK, resp.StatusCode, "%s", body)
	}, 2*time.Second, 10*time.Millisecond)

	for _, path := range []string{"/health/alive", "/admin/health/ready", "/admin/health/alive", "/admin/metrics/prometheus"} {
		resp, err := client.Get(fmt.Sprintf("http://127.0.0.1:%d%s", adminPort, path))
		require.NoError(t, err)
		_, err = io.Copy(io.Discard, resp.Body)
		require.NoError(t, err)
		require.NoError(t, resp.Body.Close())
		assert.Equalf(t, http.StatusOK, resp.StatusCode, "%s", path)
	}

	// Negative control: a request that is not a health or metrics probe must stay logged.
	negativeControl := "/admin/identities/8e5f29ec-db29-4e56-8517-75f7d4e2f1bc/sessions"
	resp, err := client.Get(fmt.Sprintf("http://127.0.0.1:%d%s", adminPort, negativeControl))
	require.NoError(t, err)
	_, err = io.Copy(io.Discard, resp.Body)
	require.NoError(t, err)
	require.NoError(t, resp.Body.Close())
	require.Equal(t, http.StatusOK, resp.StatusCode)

	// Wait for the negative control to appear in the log, then assert that none of the
	// silenced endpoints was logged. If the bug returns, the silenced paths show up in
	// this loop and fail it.
	require.EventuallyWithT(t, func(t *assert.CollectT) {
		completed := hook.completedRequestPaths()
		assert.Contains(t, completed, negativeControl)
		for _, path := range []string{"/health/ready", "/health/alive", "/admin/health/ready", "/admin/health/alive", "/admin/metrics/prometheus"} {
			assert.NotContains(t, completed, path)
		}
	}, 5*time.Second, 50*time.Millisecond)
}
