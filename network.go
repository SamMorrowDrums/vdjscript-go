package vdjscript

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// ErrScript matches every VDJScript error reply, including *ScriptError.
// Network Control reports these with HTTP status 200.
var ErrScript = errors.New("vdjscript: script error")

// ScriptCode is the numeric code in a Network Control "error:<code>" reply.
type ScriptCode int64

const (
	// CodeNoValue is returned by queries with nothing to report, such as
	// the position of an empty hot cue slot.
	CodeNoValue ScriptCode = 1
	// CodeUnsupported is returned for unknown verbs and forms the running
	// VirtualDJ does not support.
	CodeUnsupported ScriptCode = -2147467259
	// CodeBusy is transient; the same script usually succeeds when retried.
	CodeBusy ScriptCode = -2147024891
	// CodeBadArgument is returned when a verb rejects its arguments.
	CodeBadArgument ScriptCode = -2147024809
)

// ScriptError is a VDJScript error reply. errors.Is(err, ErrScript) is true.
type ScriptError struct {
	Endpoint string     // "query" or "execute"
	Code     ScriptCode // 0 when VirtualDJ gave no numeric code
}

func (e *ScriptError) Error() string {
	if e.Code == 0 {
		return "vdjscript: " + e.Endpoint + ": script error"
	}
	return fmt.Sprintf("vdjscript: %s: script error %d", e.Endpoint, e.Code)
}

func (e *ScriptError) Is(target error) bool { return target == ErrScript }

// HasCode reports whether err is a ScriptError with the given code.
func HasCode(err error, code ScriptCode) bool {
	var se *ScriptError
	return errors.As(err, &se) && se.Code == code
}

// NetworkControl is an HTTP client for the VirtualDJ Network Control plugin.
// It is safe for concurrent use, but VirtualDJ handles requests one at a
// time: batch reads with QueryMany and chain actions with Do or Apply
// instead of issuing requests in parallel.
type NetworkControl struct {
	base, token   string
	http          *http.Client
	retries       int
	verifyTimeout time.Duration
	allowed       map[Impact]bool
	fast          FastPath
}

// Option configures a NetworkControl.
type Option func(*NetworkControl)

// WithHTTPClient replaces the tuned default client. Redirects are still
// refused.
func WithHTTPClient(c *http.Client) Option {
	return func(n *NetworkControl) {
		if c != nil {
			copied := *c
			copied.CheckRedirect = noRedirect
			n.http = &copied
		}
	}
}

// WithTimeout bounds each HTTP request (default 5s). VirtualDJ can stall
// for over a second while it loads a streamed track.
func WithTimeout(d time.Duration) Option {
	return func(n *NetworkControl) {
		if d > 0 {
			n.http.Timeout = d
		}
	}
}

// WithQueryRetries sets how many times Query and QueryMany retry a
// CodeBusy reply (default 2). Execute, Do and Apply never retry.
func WithQueryRetries(n int) Option {
	return func(c *NetworkControl) {
		if n >= 0 {
			c.retries = n
		}
	}
}

// WithVerifyTimeout sets how long Apply waits for read-backs to match
// (default 250ms). Actions with their own longer timeout, such as Load,
// keep it.
func WithVerifyTimeout(d time.Duration) Option {
	return func(c *NetworkControl) {
		if d > 0 {
			c.verifyTimeout = d
		}
	}
}

func noRedirect(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }

// NewNetworkControl takes the plugin's base HTTP(S) URL and optional bearer
// token. It does not read the environment.
func NewNetworkControl(base, token string, opts ...Option) (*NetworkControl, error) {
	u, err := url.Parse(strings.TrimSpace(base))
	if err != nil || u.Hostname() == "" || (u.Scheme != "http" && u.Scheme != "https") ||
		u.User != nil || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" {
		return nil, errors.New("vdjscript: expected an HTTP(S) base URL without credentials, query, or fragment")
	}
	c := &NetworkControl{
		base: strings.TrimRight(u.String(), "/"), token: token,
		http: &http.Client{
			Timeout:       5 * time.Second,
			CheckRedirect: noRedirect,
			Transport: &http.Transport{
				// Loopback control traffic: no proxy, no compression,
				// one warm keep-alive connection.
				Proxy:               nil,
				DialContext:         (&net.Dialer{Timeout: time.Second, KeepAlive: 30 * time.Second}).DialContext,
				MaxIdleConns:        2,
				MaxIdleConnsPerHost: 2,
				IdleConnTimeout:     5 * time.Minute,
				DisableCompression:  true,
			},
		},
		retries:       2,
		verifyTimeout: 250 * time.Millisecond,
	}
	for _, o := range opts {
		o(c)
	}
	return c, nil
}

// Query evaluates an expression and returns the plugin's text response.
func (c *NetworkControl) Query(ctx context.Context, script string) (string, error) {
	for attempt := 0; ; attempt++ {
		reply, err := c.call(ctx, "query", script)
		if err == nil || !HasCode(err, CodeBusy) || attempt >= c.retries {
			return reply, err
		}
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case <-time.After(time.Duration(attempt+1) * 5 * time.Millisecond):
		}
	}
}

// batchSep separates QueryMany results; VirtualDJ text values do not
// contain ASCII unit separators.
const batchSep = "\x1f"

// QueryMany evaluates several expressions in one round trip, which costs
// about the same as a single Query. VirtualDJ does not report errors
// inside a batch: an expression that fails, such as an unknown verb,
// reads as "". Use Query when you need to tell failure from empty text.
// Expressions cannot contain backticks or double quotes; quote text
// arguments with single quotes.
func (c *NetworkControl) QueryMany(ctx context.Context, exprs ...string) ([]string, error) {
	if len(exprs) == 0 {
		return nil, nil
	}
	var b strings.Builder
	b.WriteString(`get_text "`)
	for i, e := range exprs {
		if strings.TrimSpace(e) == "" || strings.ContainsAny(e, "`\"") || strings.ContainsFunc(e, isControl) {
			return nil, fmt.Errorf("vdjscript: batch expression %d cannot be empty or contain backticks, double quotes or control characters", i)
		}
		if i > 0 {
			b.WriteString(batchSep)
		}
		b.WriteString("`" + e + "`")
	}
	b.WriteString(`"`)
	reply, err := c.Query(ctx, b.String())
	if err != nil {
		return nil, err
	}
	parts := strings.Split(reply, batchSep)
	if len(parts) != len(exprs) {
		return nil, fmt.Errorf("vdjscript: batch returned %d values for %d expressions", len(parts), len(exprs))
	}
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}
	return parts, nil
}

// Execute sends one script without retrying. The returned boolean is the
// script's result, not a guarantee of any resulting state: VirtualDJ can
// return false for actions that took effect. Use Apply to verify state.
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
	const maxReply = 1 << 20
	body, err := io.ReadAll(io.LimitReader(res.Body, maxReply+1))
	if err != nil {
		return "", fmt.Errorf("vdjscript: %s response: %w", endpoint, err)
	}
	if res.StatusCode != http.StatusOK {
		return "", fmt.Errorf("vdjscript: %s: HTTP %d", endpoint, res.StatusCode)
	}
	if len(body) > maxReply {
		return "", errors.New("vdjscript: Network Control response exceeds 1 MiB")
	}
	reply := strings.TrimSpace(string(body))
	if code, ok := strings.CutPrefix(reply, "error:"); ok {
		n, perr := strconv.ParseInt(code, 10, 64)
		if perr != nil {
			n = 0
		}
		return "", &ScriptError{Endpoint: endpoint, Code: ScriptCode(n)}
	}
	return reply, nil
}
