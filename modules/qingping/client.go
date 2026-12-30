package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

// pageSize is the most readings the history endpoint returns per request.
const pageSize = 200

// Client reads air sensor data from the Qingping cloud API.
type Client struct {
	authBase, apiBase, key, secret string
	http                           *http.Client

	mu     sync.Mutex
	token  string
	expiry time.Time
}

func NewClient(authBase, apiBase, key, secret string) *Client {
	return &Client{
		authBase: authBase, apiBase: apiBase, key: key, secret: secret,
		http: &http.Client{Timeout: 15 * time.Second},
	}
}

func (c *Client) Configured() bool { return c.key != "" && c.secret != "" }

type value struct {
	Value *float64 `json:"value"`
}

type sample struct {
	Timestamp   value `json:"timestamp"`
	Temperature value `json:"temperature"`
	Humidity    value `json:"humidity"`
	CO2         value `json:"co2"`
	PM25        value `json:"pm25"`
	PM10        value `json:"pm10"`
	Battery     value `json:"battery"`
}

func (s sample) reading() (Reading, bool) {
	if s.Timestamp.Value == nil {
		return Reading{}, false
	}
	r := Reading{Time: int64(*s.Timestamp.Value), Values: map[string]float64{}}
	// Not every sensor measures everything
	for key, v := range map[string]*float64{
		"temperature": s.Temperature.Value, "humidity": s.Humidity.Value, "co2": s.CO2.Value,
		"pm25": s.PM25.Value, "pm10": s.PM10.Value, "battery": s.Battery.Value,
	} {
		if v != nil {
			r.Values[key] = *v
		}
	}
	return r, true
}

// Latest returns the newest reading and the MAC address of the sensor it came
// from. An account can list devices that never reported, so those are skipped.
func (c *Client) Latest(ctx context.Context) (mac string, r Reading, err error) {
	var res struct {
		Devices []struct {
			Info struct {
				MAC string `json:"mac"`
			} `json:"info"`
			Data *sample `json:"data"`
		} `json:"devices"`
	}
	if err = c.get(ctx, "/devices", url.Values{}, &res); err != nil {
		return
	}
	for _, d := range res.Devices {
		if d.Data == nil {
			continue
		}
		if x, ok := d.Data.reading(); ok && x.Time > r.Time {
			mac, r = d.Info.MAC, x
		}
	}
	if mac == "" {
		err = fmt.Errorf("no sensor with data on this account")
	}
	return
}

// History returns up to pageSize readings between two Unix times.
func (c *Client) History(ctx context.Context, mac string, start, end int64) ([]Reading, error) {
	var res struct {
		Data []sample `json:"data"`
	}
	q := url.Values{
		"mac":        {mac},
		"start_time": {strconv.FormatInt(start, 10)},
		"end_time":   {strconv.FormatInt(end, 10)},
		"limit":      {strconv.Itoa(pageSize)},
	}
	if err := c.get(ctx, "/devices/data", q, &res); err != nil {
		return nil, err
	}
	out := make([]Reading, 0, len(res.Data))
	for _, s := range res.Data {
		if r, ok := s.reading(); ok {
			out = append(out, r)
		}
	}
	return out, nil
}

func (c *Client) get(ctx context.Context, path string, q url.Values, out any) error {
	token, err := c.getToken(ctx)
	if err != nil {
		return err
	}
	q.Set("timestamp", strconv.FormatInt(time.Now().UnixMilli(), 10))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.apiBase+path+"?"+q.Encode(), nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	return c.do(req, path, out)
}

func (c *Client) getToken(ctx context.Context) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.token != "" && time.Until(c.expiry) > 30*time.Second {
		return c.token, nil
	}
	form := url.Values{"grant_type": {"client_credentials"}, "scope": {"device_full_access"}}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.authBase+"/token", strings.NewReader(form.Encode()))
	if err != nil {
		return "", err
	}
	req.SetBasicAuth(c.key, c.secret)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	var res struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int    `json:"expires_in"`
	}
	if err := c.do(req, "token", &res); err != nil {
		return "", err
	}
	if res.AccessToken == "" {
		return "", fmt.Errorf("qingping token: empty response")
	}
	c.token = res.AccessToken
	c.expiry = time.Now().Add(time.Duration(res.ExpiresIn) * time.Second)
	return c.token, nil
}

func (c *Client) do(req *http.Request, what string, out any) error {
	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("qingping %s: %w", what, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusUnauthorized && what != "token" {
		c.mu.Lock()
		c.token = ""
		c.mu.Unlock()
	}
	if resp.StatusCode != http.StatusOK {
		io.Copy(io.Discard, resp.Body)
		return fmt.Errorf("qingping %s: status %d", what, resp.StatusCode)
	}
	if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
		return fmt.Errorf("qingping %s: %w", what, err)
	}
	return nil
}
