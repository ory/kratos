// Copyright © 2023 Ory Corp
// SPDX-License-Identifier: Apache-2.0

package oidc_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/oauth2"

	"github.com/ory/kratos/driver"
	"github.com/ory/kratos/driver/config"
	"github.com/ory/kratos/pkg"
	"github.com/ory/kratos/selfservice/flow/login"
	"github.com/ory/kratos/selfservice/strategy/oidc"
	"github.com/ory/kratos/x"
	"github.com/ory/x/configx"
)

func makeOIDCClaims() json.RawMessage {
	claims, _ := json.Marshal(map[string]interface{}{
		"id_token": map[string]interface{}{
			"email": map[string]bool{
				"essential": true,
			},
			"email_verified": map[string]bool{
				"essential": true,
			},
		},
	})
	return claims
}

func makeAuthCodeURL(t *testing.T, r *login.Flow, reg *driver.RegistryDefault) string {
	p := oidc.NewProviderGenericOIDC(&oidc.Configuration{
		Provider:        "generic",
		ID:              "valid",
		ClientID:        "client",
		ClientSecret:    "secret",
		IssuerURL:       "https://accounts.google.com",
		Mapper:          "file://./stub/hydra.schema.json",
		RequestedClaims: makeOIDCClaims(),
	}, reg)
	c, err := p.(oidc.OAuth2Provider).OAuth2(t.Context())
	require.NoError(t, err)
	return c.AuthCodeURL("state", p.(oidc.OAuth2Provider).AuthCodeURLOptions(r)...)
}

func TestProviderGenericOIDC_AddAuthCodeURLOptions(t *testing.T) {
	conf, reg := pkg.NewFastRegistryWithMocks(t,
		configx.WithValue(config.ViperKeyPublicBaseURL, "https://ory.sh"))
	t.Run("case=redirectURI is public base url", func(t *testing.T) {
		r := &login.Flow{ID: x.NewUUID(), Refresh: true}
		actual, err := url.ParseRequestURI(makeAuthCodeURL(t, r, reg))
		require.NoError(t, err)
		assert.Contains(t, actual.Query().Get("redirect_uri"), "https://ory.sh")
	})

	t.Run("case=redirectURI is public base url", func(t *testing.T) {
		conf.MustSet(t.Context(), config.ViperKeyOIDCBaseRedirectURL, "https://example.org")
		t.Cleanup(func() {
			conf.MustSet(t.Context(), config.ViperKeyOIDCBaseRedirectURL, nil)
		})
		r := &login.Flow{ID: x.NewUUID(), Refresh: true}
		actual, err := url.ParseRequestURI(makeAuthCodeURL(t, r, reg))
		require.NoError(t, err)
		assert.Contains(t, actual.Query().Get("redirect_uri"), "https://example.org")
	})

	t.Run("case=expect prompt to be login with forced flag", func(t *testing.T) {
		r := &login.Flow{
			ID:      x.NewUUID(),
			Refresh: true,
		}
		assert.Contains(t, makeAuthCodeURL(t, r, reg), "prompt=login")
	})

	t.Run("case=expect prompt to not be login without forced flag", func(t *testing.T) {
		r := &login.Flow{
			ID: x.NewUUID(),
		}
		assert.NotContains(t, makeAuthCodeURL(t, r, reg), "prompt=login")
	})

	t.Run("case=expect requested claims to be set", func(t *testing.T) {
		r := &login.Flow{
			ID: x.NewUUID(),
		}
		assert.Contains(t, makeAuthCodeURL(t, r, reg), "claims="+url.QueryEscape(string(makeOIDCClaims())))
	})
}

func TestProviderGenericOIDC_TokenEndpointAuthMethodsSupported(t *testing.T) {
	_, reg := pkg.NewFastRegistryWithMocks(t,
		configx.WithValue(config.ViperKeyPublicBaseURL, "https://ory.sh"))

	tests := []struct {
		name      string
		methods   []string
		wantStyle oauth2.AuthStyle
	}{
		{
			name:      "client_secret_post only uses AuthStyleInParams",
			methods:   []string{"client_secret_post"},
			wantStyle: oauth2.AuthStyleInParams,
		},
		{
			name:      "client_secret_basic only uses AuthStyleInHeader",
			methods:   []string{"client_secret_basic"},
			wantStyle: oauth2.AuthStyleInHeader,
		},
		{
			name:      "both basic and post preserves AuthStyleAutoDetect",
			methods:   []string{"client_secret_basic", "client_secret_post"},
			wantStyle: oauth2.AuthStyleAutoDetect,
		},
		{
			name:      "omitted preserves AuthStyleAutoDetect",
			methods:   nil,
			wantStyle: oauth2.AuthStyleAutoDetect,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var tokenCalls atomic.Int32
			var ts *httptest.Server
			ts = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case "/.well-known/openid-configuration":
					doc := map[string]any{
						"issuer":                 ts.URL,
						"authorization_endpoint": ts.URL + "/authorize",
						"token_endpoint":         ts.URL + "/token",
						"jwks_uri":               ts.URL + "/jwks",
					}
					if tc.methods != nil {
						doc["token_endpoint_auth_methods_supported"] = tc.methods
					}
					w.Header().Set("Content-Type", "application/json")
					require.NoError(t, json.NewEncoder(w).Encode(doc))
				case "/token":
					call := tokenCalls.Add(1)
					if tc.wantStyle == oauth2.AuthStyleInParams {
						// Simulate a strict provider that rejects Basic auth and consumes single-use codes.
						if _, _, hasBasic := r.BasicAuth(); hasBasic {
							w.WriteHeader(http.StatusUnauthorized)
							_, _ = w.Write([]byte(`{"error":"access_denied"}`))
							return
						}
						if call > 1 {
							w.WriteHeader(http.StatusBadRequest)
							_, _ = w.Write([]byte(`{"error":"invalid_grant"}`))
							return
						}
						require.NoError(t, r.ParseForm())
						assert.Equal(t, "test-client", r.Form.Get("client_id"))
						assert.Equal(t, "test-secret", r.Form.Get("client_secret"))
					}
					w.Header().Set("Content-Type", "application/json")
					_, _ = w.Write([]byte(`{"access_token":"tok","token_type":"Bearer","expires_in":3600}`))
				default:
					http.NotFound(w, r)
				}
			}))
			t.Cleanup(ts.Close)

			p := oidc.NewProviderGenericOIDC(&oidc.Configuration{
				Provider:     "generic",
				ID:           "test",
				ClientID:     "test-client",
				ClientSecret: "test-secret",
				IssuerURL:    ts.URL,
				Mapper:       "file://./stub/hydra.schema.json",
			}, reg)

			cfg, err := p.(oidc.OAuth2Provider).OAuth2(t.Context())
			require.NoError(t, err)
			assert.Equal(t, tc.wantStyle, cfg.Endpoint.AuthStyle)

			if tc.wantStyle == oauth2.AuthStyleInParams {
				tok, err := cfg.Exchange(t.Context(), "single-use-code")
				require.NoError(t, err)
				assert.Equal(t, "tok", tok.AccessToken)
				assert.Equal(t, int32(1), tokenCalls.Load(), "should exchange token in a single request without Basic auth probe")
			}
		})
	}
}
