package provider

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"

	"github.com/archestra-ai/archestra/terraform-provider-archestra/internal/client"
	"github.com/google/uuid"
)

// webhookTriggerAPI calls /api/webhook-triggers. The generated client covers
// the release in platform-version.txt, which has no webhook triggers; once it
// does, the generated methods replace this file.
type webhookTriggerAPI struct {
	client *client.Client
}

// webhookTriggerResult is a response with its body already read.
type webhookTriggerResult struct {
	status int
	Body   []byte
}

func (r *webhookTriggerResult) StatusCode() int { return r.status }

func newWebhookTriggerAPI(c *client.ClientWithResponses) (*webhookTriggerAPI, error) {
	base, ok := c.ClientInterface.(*client.Client)
	if !ok {
		return nil, fmt.Errorf("expected *client.Client, got %T", c.ClientInterface)
	}
	return &webhookTriggerAPI{client: base}, nil
}

func (a *webhookTriggerAPI) create(ctx context.Context, body []byte) (*webhookTriggerResult, error) {
	return a.do(ctx, http.MethodPost, body)
}

func (a *webhookTriggerAPI) get(ctx context.Context, id uuid.UUID) (*webhookTriggerResult, error) {
	return a.do(ctx, http.MethodGet, nil, id.String())
}

func (a *webhookTriggerAPI) update(ctx context.Context, id uuid.UUID, body []byte) (*webhookTriggerResult, error) {
	return a.do(ctx, http.MethodPatch, body, id.String())
}

func (a *webhookTriggerAPI) delete(ctx context.Context, id uuid.UUID) (*webhookTriggerResult, error) {
	return a.do(ctx, http.MethodDelete, nil, id.String())
}

// do sends one request the way the generated client does: same server, HTTP
// client and authentication.
func (a *webhookTriggerAPI) do(ctx context.Context, method string, body []byte, segments ...string) (*webhookTriggerResult, error) {
	endpoint, err := url.JoinPath(a.client.Server, append([]string{"api", "webhook-triggers"}, segments...)...)
	if err != nil {
		return nil, err
	}
	var payload io.Reader
	if body != nil {
		payload = bytes.NewReader(body)
	}
	request, err := http.NewRequestWithContext(ctx, method, endpoint, payload)
	if err != nil {
		return nil, err
	}
	if body != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	for _, edit := range a.client.RequestEditors {
		if err := edit(ctx, request); err != nil {
			return nil, err
		}
	}
	response, err := a.client.Client.Do(request)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	content, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, err
	}
	return &webhookTriggerResult{status: response.StatusCode, Body: content}, nil
}
