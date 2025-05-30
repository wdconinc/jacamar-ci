// SPDX-License-Identifier: (Apache-2.0 OR MIT)

package web

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const (
	defaultTimeout = 10 * time.Second
)

type clientManager struct {
	web httpClient
}

type httpClient interface {
	Do(req *http.Request) (*http.Response, error)
}

type Client interface {
	// GetJSON make GET request to target URL, response unmarshaled into interface,
	// any supplied headers will be set.
	GetJSON(tarURL string, v any) error
}

func DefaultClient() Client {
	return clientManager{
		web: &http.Client{
			Timeout: defaultTimeout,
		},
	}
}

func CustomClient(c *http.Client) Client {
	if c == nil {
		return DefaultClient()
	}

	if c.Timeout == 0 {
		c.Timeout = defaultTimeout // disallow unspecified timeouts
	}

	return clientManager{
		web: c,
	}
}

func (cm clientManager) GetJSON(tarURL string, v any) error {
	ctx, cancel := context.WithTimeout(context.Background(), defaultTimeout)
	defer cancel()

	resp, err := cm.makeRequest(ctx, tarURL, http.MethodGet, nil)
	if err != nil {
		return err
	}
	defer safeClose(resp)

	if resp.StatusCode > http.StatusOK || resp.StatusCode > 300 {
		return invalidReq(resp)
	}

	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read response body: %w", err)
	}

	if err = json.Unmarshal(b, v); err != nil {
		return fmt.Errorf("failed to decode response, %w", err)
	}

	return nil
}

//

func safeClose(resp *http.Response) {
	if resp != nil {
		_ = resp.Body.Close()
	}
}

func invalidReq(resp *http.Response) (err error) {
	err = fmt.Errorf("invalid response (%v) received from http request", resp.StatusCode)

	var buf strings.Builder
	i, _ := io.Copy(&buf, resp.Body)
	if i != 0 {
		err = fmt.Errorf("%w: %s", err, buf.String())
	}

	return
}

func (cm clientManager) makeRequest(
	ctx context.Context,
	tarURL, method string,
	body io.Reader,
) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, method, tarURL, body)
	if err != nil {
		return nil, fmt.Errorf("unable to establish NewRequest: %w", err)
	}

	resp, err := cm.web.Do(req)
	if err != nil {
		return resp, fmt.Errorf("unable to complete http request: %w", err)
	}

	return resp, nil
}
