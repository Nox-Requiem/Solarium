package main

// The page may not ask an address on the home network by itself, so its requests to the home
// server (Gravity) go through here. What they carry is already locked.

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

var toServer = &http.Client{Transport: &http.Transport{Proxy: http.ProxyFromEnvironment, MaxIdleConnsPerHost: 40, IdleConnTimeout: 90 * time.Second}, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

// asked is one request to the home server.
type asked struct {
	Method, URL string
	Headers     map[string]string
	Timeout     int
	Body        []byte
}

// allowed: only a sync server's own addresses, whatever the page asks for.
func (q *asked) allowed() bool {
	u, err := url.Parse(q.URL)
	return err == nil && (u.Path == "/hello" || strings.HasPrefix(u.Path, "/v1/"))
}

// do gives the answer whole or not at all; its headers as JSON.
func (q *asked) do(ctx context.Context) (status int, head, body []byte, err error) {
	ctx, stop := context.WithTimeout(ctx, time.Duration(min(max(q.Timeout, 1000), 600000))*time.Millisecond)
	defer stop()
	req, err := http.NewRequestWithContext(ctx, q.Method, q.URL, bytes.NewReader(q.Body))
	if err != nil {
		return
	}
	for k, v := range q.Headers {
		req.Header.Set(k, v)
	}
	a, err := toServer.Do(req)
	if err != nil {
		return
	}
	defer a.Body.Close()
	if body, err = io.ReadAll(a.Body); err != nil {
		return
	}
	h := map[string]string{}
	for k := range a.Header {
		h[strings.ToLower(k)] = a.Header.Get(k)
	}
	head, err = json.Marshal(h)
	return a.StatusCode, head, body, err
}

func passOn(w http.ResponseWriter, r *http.Request) {
	var q asked
	to, err := url.QueryUnescape(strings.ReplaceAll(r.Header.Get("X-To"), "+", "%2B"))
	if err == nil {
		err = json.Unmarshal([]byte(to), &q)
	}
	if err != nil || r.Method != "POST" || !q.allowed() {
		http.Error(w, "bad request", 400)
		return
	}
	if q.Body, err = io.ReadAll(r.Body); err != nil {
		return
	}
	status, head, body, err := q.do(r.Context())
	if err != nil {
		http.Error(w, err.Error(), 502)
		return
	}
	w.Header().Set("X-Status", strconv.Itoa(status))
	w.Header().Set("X-Headers", url.PathEscape(string(head)))
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Write(body)
}

const (
	call   = "solless-sync?"
	answer = "solless-sync! " // and the port
)

// findServers asks the home network for servers, for as long as ctx lasts: "192.168.1.20:47931".
func findServers(ctx context.Context) []string {
	out := []string{}
	c, err := net.ListenUDP("udp4", nil)
	if err != nil {
		return out
	}
	defer c.Close()
	go func() {
		to := []net.IP{net.IPv4bcast, net.IPv4(127, 0, 0, 1)}
		eachAddress(func(_ string, n *net.IPNet) {
			ip, m := n.IP.To4(), n.Mask
			if len(m) == 4 && !tailscale(ip) {
				to = append(to, net.IPv4(ip[0]|^m[0], ip[1]|^m[1], ip[2]|^m[2], ip[3]|^m[3]))
			}
		})
		for i := 0; i < 3 && ctx.Err() == nil; i++ { // such a call can get lost
			for _, ip := range to {
				c.WriteToUDP([]byte(call), &net.UDPAddr{IP: ip, Port: 47931})
			}
			time.Sleep(250 * time.Millisecond)
		}
	}()
	if d, ok := ctx.Deadline(); ok {
		c.SetReadDeadline(d)
	}
	seen, b := map[string]bool{}, make([]byte, 64)
	for ctx.Err() == nil {
		n, from, err := c.ReadFromUDP(b)
		if err != nil {
			if e, ok := err.(net.Error); ok && e.Timeout() {
				break
			}
			time.Sleep(20 * time.Millisecond)
			continue
		}
		p, ok := strings.CutPrefix(string(b[:n]), answer)
		if v, err := strconv.Atoi(p); !ok || err != nil || v < 1 || v > 65535 {
			continue
		}
		if at := net.JoinHostPort(from.IP.String(), p); !seen[at] {
			seen[at] = true
			out = append(out, at)
		}
	}
	return out
}

func eachAddress(fn func(name string, n *net.IPNet)) {
	ifs, _ := net.Interfaces()
	for _, i := range ifs {
		if i.Flags&net.FlagUp == 0 || i.Flags&net.FlagLoopback != 0 || inside(i.Name) {
			continue
		}
		as, _ := i.Addrs()
		for _, a := range as {
			if n, ok := a.(*net.IPNet); ok {
				if ip := n.IP.To4(); ip != nil && !ip.IsLinkLocalUnicast() {
					fn(i.Name, n)
				}
			}
		}
	}
}

// inside: networks that only exist within this computer
func inside(name string) bool {
	for _, p := range []string{"docker", "br-", "veth", "virbr", "vEthernet", "VirtualBox", "VMware"} {
		if strings.HasPrefix(name, p) {
			return true
		}
	}
	return false
}

func tailscale(ip net.IP) bool { ip = ip.To4(); return ip != nil && ip[0] == 100 && ip[1]&0xc0 == 64 }
