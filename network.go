package vdjscript

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// ErrScript indicates that Network Control returned a VDJScript error,
// which can happen even when the HTTP response status is 200.
var ErrScript = errors.New("vdjscript: script error")

// NetworkControl is an HTTP client for the VirtualDJ Network Control plugin.
type NetworkControl struct {
	base, token string
	http        *http.Client
}

// NewNetworkControl takes the plugin's base HTTP(S) URL and optional bearer
// token. It does not read the environment or follow redirects.
func NewNetworkControl(base, token string) (*NetworkControl, error) {
	u, err := url.Parse(strings.TrimSpace(base))
	if err != nil || u.Hostname() == "" || (u.Scheme != "http" && u.Scheme != "https") ||
		u.User != nil || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" {
		return nil, errors.New("vdjscript: expected an HTTP(S) base URL without credentials, query, or fragment")
	}
	return &NetworkControl{
		base: strings.TrimRight(u.String(), "/"), token: token,
		http: &http.Client{
			Timeout:       5 * time.Second,
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
	}, nil
}

// Query evaluates an expression and returns the plugin's text response.
func (c *NetworkControl) Query(ctx context.Context, script string) (string, error) {
	return c.call(ctx, "query", script)
}

// Execute sends one action without retrying. The returned boolean is the
// action's result, not a guarantee of any resulting state.
func (c *NetworkControl) Execute(ctx context.Context, script string) (bool, error) {
	reply, err := c.call(ctx, "execute", script)
	if err != nil {
		return false, err
	}
	switch reply {
	case "true":
		return true, nil
	case "false":
		return false, nil
	default:
		return false, errors.New("vdjscript: unexpected execute response")
	}
}

func (c *NetworkControl) call(ctx context.Context, endpoint, script string) (string, error) {
	if c == nil || c.http == nil || strings.TrimSpace(script) == "" {
		return "", errors.New("vdjscript: initialized client and nonempty script required")
	}
	form := url.Values{"script": {script}}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.base+"/"+endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return "", fmt.Errorf("vdjscript: %s request: %w", endpoint, err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	res, err := c.http.Do(req)
	if err != nil {
		return "", fmt.Errorf("vdjscript: %s: %w", endpoint, err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return "", fmt.Errorf("vdjscript: %s: HTTP %d", endpoint, res.StatusCode)
	}
	const maxReply = 1 << 20
	body, err := io.ReadAll(io.LimitReader(res.Body, maxReply+1))
	if err != nil {
		return "", fmt.Errorf("vdjscript: %s response: %w", endpoint, err)
	}
	if len(body) > maxReply {
		return "", errors.New("vdjscript: Network Control response exceeds 1 MiB")
	}
	reply := strings.TrimSpace(string(body))
	if code, ok := strings.CutPrefix(reply, "error:"); ok {
		if code != "" && strings.Trim(code, "-0123456789") == "" {
			return "", fmt.Errorf("%w (%s)", ErrScript, code)
		}
		return "", ErrScript
	}
	return reply, nil
}
