// Copyright © 2026 Ory Corp
// SPDX-License-Identifier: Apache-2.0

package config_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/ory/x/configx"
	"github.com/ory/x/contextx"
	"github.com/ory/x/logrusx"

	"github.com/ory/kratos/driver/config"
)

func TestCourierTemplatesAuthenticatorKeyAddedSchema(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	p := config.MustNew(t, logrusx.New("", ""), &contextx.Default{},
		configx.WithValues(map[string]any{
			"courier.templates.authenticator_key_added.email.subject":        "file:///tmp/subject.gotmpl",
			"courier.templates.authenticator_key_added.email.body.html":      "file:///tmp/body.html.gotmpl",
			"courier.templates.authenticator_key_added.email.body.plaintext": "file:///tmp/body.plaintext.gotmpl",
			"courier.templates.authenticator_key_added.sms.body.plaintext":   "file:///tmp/sms.plaintext.gotmpl",
		}),
	)

	emailTmpl := p.CourierTemplatesAuthenticatorKeyAdded(ctx)
	assert.Equal(t, "file:///tmp/subject.gotmpl", emailTmpl.Subject)
	assert.Equal(t, "file:///tmp/body.html.gotmpl", emailTmpl.Body.HTML)
	assert.Equal(t, "file:///tmp/body.plaintext.gotmpl", emailTmpl.Body.PlainText)

	smsTmpl := p.CourierSMSTemplatesAuthenticatorKeyAdded(ctx)
	assert.Equal(t, "file:///tmp/sms.plaintext.gotmpl", smsTmpl.Body.PlainText)
}
