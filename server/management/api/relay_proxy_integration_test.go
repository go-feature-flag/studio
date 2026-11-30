package api_test

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gofeatureflag/flag-management-system/server/management/model"
	"github.com/gofeatureflag/flag-management-system/server/management/repository"
	"github.com/moby/moby/api/types/container"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
	"golang.org/x/mod/semver"
)

// The relay proxy under test. latest on purpose, pulled on every run so a
// cached image can't stand in for it: the test checks Studio against what
// users run today (studio.url needs v1.59.0 or later).
const relayProxyImage = "gofeatureflag/go-feature-flag:latest"

// serveOnHost serves h on every interface and returns its port: a relay proxy
// container reaches the test through the Docker host gateway, not the
// loopback. (testcontainers' WithHostPortAccess opens its tunnel only once the
// container is ready, too late for a relay proxy that loads its flagSets at
// startup.)
func serveOnHost(t *testing.T, h http.Handler) int {
	t.Helper()
	listener, err := net.Listen("tcp", "0.0.0.0:0")
	require.NoError(t, err)
	srv := httptest.NewUnstartedServer(h)
	_ = srv.Listener.Close()
	srv.Listener = listener
	srv.Start()
	t.Cleanup(srv.Close)
	return listener.Addr().(*net.TCPAddr).Port
}

// webhookCall is one request a relay proxy's webhook exporter sent.
type webhookCall struct {
	header http.Header
	body   []byte
}

// webhookCollector records the calls of webhook exporters, by path.
type webhookCollector struct {
	mu    sync.Mutex
	calls map[string][]webhookCall
}

func (w *webhookCollector) ServeHTTP(rw http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	w.mu.Lock()
	defer w.mu.Unlock()
	w.calls[r.URL.Path] = append(w.calls[r.URL.Path], webhookCall{header: r.Header.Clone(), body: body})
	rw.WriteHeader(http.StatusOK)
}

func (w *webhookCollector) received(path string) []webhookCall {
	w.mu.Lock()
	defer w.mu.Unlock()
	return slices.Clone(w.calls[path])
}

// A real relay proxy loads its flagSets from Studio (studio.url), evaluates
// the flags its http retriever reads back from Studio, picks up a flag change
// on the next poll, and sends evaluation and tracking events to the exporters
// configured in Studio.
func TestRelayProxyLoadsFlagSetsFromStudio(t *testing.T) {
	e, auth := routesServer(t) // skips without Docker, like every DB test
	f := routesSeed(t, auth)
	_, err := repository.NewFlagsetRepo(f.db).Update(t.Context(), f.ids["flagset"],
		&model.UpdateFlagsetRequest{PollingInterval: new(1000)})
	require.NoError(t, err)
	secret := rotateRelayProxySecret(t, e, f)
	studioPort := serveOnHost(t, e)

	// Exporters saved through Studio's API, as the web UI does: the relay
	// proxy only starts, and exports, if every key Studio sends is one it
	// reads. Webhooks are the kind a test can watch without a cloud account.
	webhooks := &webhookCollector{calls: map[string][]webhookCall{}}
	hookURL := fmt.Sprintf("http://host.docker.internal:%d", serveOnHost(t, webhooks))
	exporters := fmt.Sprintf(`{"exporters":[
		{"name":"evaluations","kind":"webhook","enabled":true,"endpointUrl":"%[1]s/feature","secret":"shh",
		 "headers":{"X-Studio":"exporters"},"meta":{"env":"test"},"flushInterval":200,"maxEventInMemory":1},
		{"name":"purchases","kind":"webhook","enabled":true,"eventType":"tracking","endpointUrl":"%[1]s/tracking",
		 "flushInterval":200},
		{"name":"paused","kind":"webhook","enabled":false,"endpointUrl":"%[1]s/disabled","flushInterval":200,
		 "maxEventInMemory":1}]}`, hookURL)
	rec := f.do(e, "PUT", "/api/v1/flagsets/{flagset}/exporters", teamAdmin, exporters)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())

	proxyConf := fmt.Sprintf(`server:
  mode: http
  port: 1031
studio:
  url: http://host.docker.internal:%d/api/v1/relay-proxy/flagsets.json
  pollingInterval: 1000
  headers:
    Authorization:
      - Bearer %s
`, studioPort, secret)
	proxy, err := testcontainers.Run(t.Context(), relayProxyImage,
		testcontainers.WithAlwaysPull(),
		testcontainers.WithHostConfigModifier(func(hc *container.HostConfig) {
			hc.ExtraHosts = append(hc.ExtraHosts, "host.docker.internal:host-gateway")
		}),
		testcontainers.WithExposedPorts("1031/tcp"),
		testcontainers.WithFiles(testcontainers.ContainerFile{
			Reader: strings.NewReader(proxyConf), ContainerFilePath: "/goff/goff-proxy.yaml", FileMode: 0o644,
		}),
		testcontainers.WithWaitStrategyAndDeadline(time.Minute,
			wait.ForHTTP("/health").WithPort("1031/tcp")),
	)
	testcontainers.CleanupContainer(t, proxy)
	require.NoError(t, err)
	t.Cleanup(func() {
		if t.Failed() {
			// Not t.Context(): it is canceled before the cleanups run, so the logs never showed.
			logs, err := proxy.Logs(context.Background())
			if err == nil {
				b, _ := io.ReadAll(logs)
				t.Logf("relay proxy logs:\n%s", b)
			}
		}
	})
	endpoint, err := proxy.PortEndpoint(t.Context(), "1031/tcp", "http")
	require.NoError(t, err)

	post := func(path, body string) *http.Response {
		req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, endpoint+path, bytes.NewBufferString(body))
		require.NoError(t, err)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer goff_test") // the flagset's API key, seeded by routesSeed
		res, err := http.DefaultClient.Do(req)
		require.NoError(t, err)
		t.Cleanup(func() { _ = res.Body.Close() })
		return res
	}
	evaluate := func() map[string]any {
		res := post("/ofrep/v1/evaluate/flags/flag", `{"context":{"targetingKey":"user-1"}}`)
		var body map[string]any
		require.NoError(t, json.NewDecoder(res.Body).Decode(&body))
		return body
	}

	got := evaluate()
	assert.Equal(t, true, got["value"], got)
	assert.Equal(t, "on", got["variant"], got)

	// The evaluation reaches the feature exporter, signed with its secret and
	// carrying its headers and meta.
	var call webhookCall
	require.EventuallyWithT(t, func(c *assert.CollectT) {
		calls := webhooks.received("/feature")
		if assert.NotEmpty(c, calls) {
			call = calls[0]
		}
	}, 30*time.Second, 200*time.Millisecond, "the relay proxy exports the evaluation")
	assert.Equal(t, "exporters", call.header.Get("X-Studio"))
	mac := hmac.New(sha256.New, []byte("shh"))
	mac.Write(call.body)
	assert.Equal(t, "sha256="+hex.EncodeToString(mac.Sum(nil)), call.header.Get("X-Hub-Signature-256"))
	var payload struct {
		Meta   map[string]string `json:"meta"`
		Events []map[string]any  `json:"events"`
	}
	require.NoError(t, json.Unmarshal(call.body, &payload), string(call.body))
	assert.Equal(t, "test", payload.Meta["env"])
	require.NotEmpty(t, payload.Events)
	assert.Equal(t, "feature", payload.Events[0]["kind"])
	assert.Equal(t, "flag", payload.Events[0]["key"])

	// A tracking event goes to the tracking exporter only.
	res := post("/v1/data/collector", fmt.Sprintf(`{"events":[{"kind":"tracking","key":"checkout",
		"contextKind":"user","userKey":"user-1","creationDate":%d,"evaluationContext":{"targetingKey":"user-1"},
		"trackingEventDetails":{"value":42}}]}`, time.Now().Unix()))
	require.Equal(t, http.StatusOK, res.StatusCode)
	require.EventuallyWithT(t, func(c *assert.CollectT) {
		calls := webhooks.received("/tracking")
		if assert.NotEmpty(c, calls) {
			assert.Contains(c, string(calls[0].body), `"key":"checkout"`)
		}
	}, 30*time.Second, 200*time.Millisecond, "the relay proxy exports the tracking event")
	for _, c := range webhooks.received("/feature") {
		assert.NotContains(t, string(c.body), "checkout", "a tracking event is not a feature event")
	}
	// Flushed as often as the others, it would have sent the evaluation by now.
	assert.Empty(t, webhooks.received("/disabled"), "a disabled exporter is left out")

	rec = f.do(e, "POST", "/api/v1/flags/{flag}/disable", editor, `{"disabled":true}`)
	require.Equal(t, http.StatusNoContent, rec.Code, rec.Body.String())
	assert.EventuallyWithT(t, func(c *assert.CollectT) {
		assert.Equal(c, "DISABLED", evaluate()["reason"])
	}, 30*time.Second, 500*time.Millisecond, "the relay proxy polls the flag change from Studio")

	t.Run("revoked keys stop working", func(t *testing.T) {
		health, err := http.NewRequestWithContext(t.Context(), http.MethodGet, endpoint+"/health", nil)
		require.NoError(t, err)
		res, err := http.DefaultClient.Do(health)
		require.NoError(t, err)
		_ = res.Body.Close()
		// Up to v1.59.1 a running relay proxy keeps a revoked key working in these cases (see
		// TODOS.md, P0). A newer release, or a local build ("localdev"), must not.
		version := "v" + strings.TrimPrefix(res.Header.Get("X-GOFEATUREFLAG-VERSION"), "v")
		if semver.IsValid(version) && semver.Compare(version, "v1.59.1") <= 0 {
			t.Skipf("relay proxy %s keeps revoked keys working until restart", version)
		}

		// status evaluates the flag with an API key and returns the relay proxy's status code.
		status := func(key string) int {
			req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, endpoint+"/ofrep/v1/evaluate/flags/flag",
				bytes.NewBufferString(`{"context":{"targetingKey":"user-1"}}`))
			require.NoError(t, err)
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Authorization", "Bearer "+key)
			res, err := http.DefaultClient.Do(req)
			require.NoError(t, err)
			_ = res.Body.Close()
			return res.StatusCode
		}
		eventuallyStatus := func(key string, want int, msg string) {
			t.Helper()
			assert.EventuallyWithT(t, func(c *assert.CollectT) {
				assert.Equal(c, want, status(key))
			}, 30*time.Second, 500*time.Millisecond, msg)
		}
		createKey := func() (id, key string) {
			rec := f.do(e, "POST", "/api/v1/flagsets/{flagset}/api-keys", teamAdmin, `{"label":"next"}`)
			require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())
			var created struct {
				Data struct {
					ID     string `json:"id"`
					APIKey string `json:"apiKey"`
				} `json:"data"`
			}
			require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &created))
			return created.Data.ID, created.Data.APIKey
		}

		// The webhook exporters above have sent events, which used to make every reload look
		// like a settings change and drop its key changes.
		nextID, nextKey := createKey()
		eventuallyStatus(nextKey, http.StatusOK, "a new key works without a restart")

		// A key revoked while a settings change waits for a restart stops working anyway.
		rec := f.do(e, "PATCH", "/api/v1/flagsets/{flagset}", teamAdmin, `{"pollingInterval":2000}`)
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		rec = f.do(e, "DELETE", "/api/v1/flagsets/{flagset}/api-keys/{key}", teamAdmin, "")
		require.Equal(t, http.StatusNoContent, rec.Code, rec.Body.String())
		eventuallyStatus("goff_test", http.StatusUnauthorized, "a key revoked with a settings change pending stops working")
		assert.Equal(t, http.StatusOK, status(nextKey))

		// Revoking the last key leaves Studio with no flagset: the relay proxy stops evaluating.
		rec = f.do(e, "DELETE", "/api/v1/flagsets/{flagset}/api-keys/"+nextID, teamAdmin, "")
		require.Equal(t, http.StatusNoContent, rec.Code, rec.Body.String())
		eventuallyStatus(nextKey, http.StatusUnauthorized, "the last key, once revoked, stops working")

		// A new key brings the flagset back, and removing the last flagset stops it again.
		_, lastKey := createKey()
		eventuallyStatus(lastKey, http.StatusOK, "the relay proxy picks the flagset up again")
		rec = f.do(e, "DELETE", "/api/v1/flagsets/{flagset}", teamAdmin, "")
		require.Equal(t, http.StatusNoContent, rec.Code, rec.Body.String())
		eventuallyStatus(lastKey, http.StatusUnauthorized, "the last flagset, once removed, stops evaluating")
	})
}
