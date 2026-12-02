// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: Apache-2.0

package soap

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

type mockRT struct{}

func (m mockRT) RoundTrip(req *http.Request) (*http.Response, error) {
	var res http.Response
	res.Header = req.Header.Clone()
	return &res, nil
}

func TestUserAgent(t *testing.T) {
	tests := []struct {
		name  string
		agent string
	}{
		{name: "default agent", agent: ""},
		{name: "custom agent", agent: "govmomi-test/0.0.0"},
	}

	const rawURL = "https://vcenter.local"
	u, err := url.Parse(rawURL)
	if err != nil {
		t.Fatalf("parse url: %v", err)
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			c := NewClient(u, false)
			c.Transport = &mockRT{}

			req, err := http.NewRequest(http.MethodPost, rawURL, nil)
			if err != nil {
				t.Fatalf("create request: %v", err)
			}

			if test.agent != "" {
				c.UserAgent = test.agent
			}

			if err = c.Do(context.Background(), req, func(response *http.Response) error {
				got := response.Header.Get("user-agent")
				want := func() string {
					if test.agent == "" {
						return defaultUserAgent
					}
					return test.agent
				}

				if got != want() {
					return fmt.Errorf("user-agent header mismatch: got=%s want=%s", got, want())
				}
				return nil
			}); err != nil {
				t.Errorf("user-agent header validation failed: %v", err)
			}
		})
	}
}

func TestSplitHostPort(t *testing.T) {
	tests := []struct {
		url  string
		host string
		port string
	}{
		{"127.0.0.1", "127.0.0.1", ""},
		{"*:1234", "*", "1234"},
		{"127.0.0.1:80", "127.0.0.1", "80"},
		{"[::1]:6767", "[::1]", "6767"},
		{"[::1]", "[::1]", ""},
	}

	for _, test := range tests {
		host, port := splitHostPort(test.url)
		if host != test.host {
			t.Errorf("(%s) %s != %s", test.url, host, test.host)
		}
		if port != test.port {
			t.Errorf("(%s) %s != %s", test.url, port, test.port)
		}
	}
}

func TestMultipleCAPaths(t *testing.T) {
	err := setCAsOnClient("fixtures/invalid-cert.pem:fixtures/valid-cert.pem")

	certErr, ok := err.(errInvalidCACertificate)
	if !ok {
		t.Fatalf("Expected errInvalidCACertificate to occur")
	}
	if certErr.File != "fixtures/invalid-cert.pem" {
		t.Fatalf("Expected Err to show invalid file")
	}
}

func TestInvalidRootCAPath(t *testing.T) {
	err := setCAsOnClient("fixtures/there-is-no-such-file")

	if _, ok := err.(*os.PathError); !ok {
		t.Fatalf("os.PathError should have occurred: %#v", err)
	}
}

func TestValidRootCAs(t *testing.T) {
	err := setCAsOnClient("fixtures/valid-cert.pem")
	if err != nil {
		t.Fatalf("Err should not have occurred: %#v", err)
	}
}

func TestInvalidRootCAs(t *testing.T) {
	err := setCAsOnClient("fixtures/invalid-cert.pem")

	certErr, ok := err.(errInvalidCACertificate)
	if !ok {
		t.Fatalf("Expected errInvalidCACertificate to occur")
	}
	if certErr.File != "fixtures/invalid-cert.pem" {
		t.Fatalf("Expected Err to show invalid file")
	}
}

func setCAsOnClient(cas string) error {
	url := &url.URL{
		Scheme: "https",
		Host:   "some.host.tld:8080",
	}
	insecure := false

	client := NewClient(url, insecure)

	return client.SetRootCAs(cas)
}

func TestParseURL(t *testing.T) {
	tests := []struct {
		name    string
		s       string
		want    *url.URL
		wantErr bool
	}{
		{
			name: "empty URL should return null",
			want: nil,
		},
		{
			name: "just endpoint should return full URL",
			s:    "some.vcenter.tld",
			want: &url.URL{
				Scheme: "https",
				Path:   "/sdk",
				Host:   "some.vcenter.tld",
				User:   url.UserPassword("", ""),
			},
		},
		{
			name: "URL with / on suffix should be trimmed",
			s:    "https://some.vcenter.tld/",
			want: &url.URL{
				Scheme: "https",
				Path:   "/sdk",
				Host:   "some.vcenter.tld",
				User:   url.UserPassword("", ""),
			},
		},
		{
			name: "URL with user and password should be used",
			s:    "https://user:password@some.vcenter.tld",
			want: &url.URL{
				Scheme: "https",
				Path:   "/sdk",
				Host:   "some.vcenter.tld",
				User:   url.UserPassword("user", "password"),
			},
		},
		{
			name: "existing path should be used",
			s:    "https://some.vcenter.tld/othersdk",
			want: &url.URL{
				Scheme: "https",
				Path:   "/othersdk",
				Host:   "some.vcenter.tld",
				User:   url.UserPassword("", ""),
			},
		},
		{
			name:    "Invalid URL should be rejected",
			s:       "https://user:password@some.vcenter.tld:xpto1234",
			want:    nil,
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseURL(tt.s)
			if (err != nil) != tt.wantErr {
				t.Errorf("ParseURL() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("ParseURL() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestSessionCookie(t *testing.T) {
	u := &url.URL{
		Scheme: "http",
		Host:   "localhost:1080",
		Path:   "sdk", // see comment in Client.SessionCookie
	}

	c := NewClient(u, true)

	cookie := &http.Cookie{
		Name:     SessionCookieName,
		Value:    "ANY",
		Path:     "/",
		Domain:   "localhost",
		HttpOnly: true,
		Secure:   false,
	}

	c.Jar.SetCookies(u, []*http.Cookie{cookie})

	val := c.SessionCookie()
	if val == nil {
		t.Fatal("no session cookie")
	}
}

// trackedBody records whether Close was called on an HTTP response body.
type trackedBody struct {
	io.ReadCloser
	closed atomic.Bool
}

func (b *trackedBody) Close() error {
	b.closed.Store(true)
	return b.ReadCloser.Close()
}

// trackingTransport wraps a RoundTripper and records response bodies so tests
// can assert they were closed.
type trackingTransport struct {
	base   http.RoundTripper
	bodies []*trackedBody
}

func (t *trackingTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	resp, err := t.base.RoundTrip(req)
	if err == nil && resp != nil && resp.Body != nil {
		body := &trackedBody{ReadCloser: resp.Body}
		t.bodies = append(t.bodies, body)
		resp.Body = body
	}
	return resp, err
}

const validVimServiceVersions = `<?xml version="1.0" encoding="UTF-8"?>
<namespaces version="1.0">
 <namespace>
  <name>urn:vim25</name>
  <version>8.0.3</version>
  <priorVersions>
   <version>7.0</version>
  </priorVersions>
 </namespace>
</namespaces>
`

func TestUseServiceVersionClosesResponseBody(t *testing.T) {
	for _, tc := range []struct {
		name    string
		status  int
		body    string
		wantErr string
		wantNS  string
		wantVer string
	}{
		{
			name:    "nonempty 503 response",
			status:  http.StatusServiceUnavailable,
			body:    "temporarily unavailable",
			wantErr: "503 Service Unavailable",
		},
		{
			name:    "malformed XML",
			status:  http.StatusOK,
			body:    "<namespaces>",
			wantErr: "xml.Decode",
		},
		{
			name:    "valid vimServiceVersions document",
			status:  http.StatusOK,
			body:    validVimServiceVersions,
			wantNS:  "urn:vim25",
			wantVer: "8.0.3",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/sdk/vimServiceVersions.xml" {
					http.NotFound(w, r)
					return
				}
				w.WriteHeader(tc.status)
				_, _ = io.WriteString(w, tc.body)
			}))
			defer server.Close()

			u, err := ParseURL(server.URL + "/sdk")
			if err != nil {
				t.Fatal(err)
			}
			client := NewClient(u, false)
			client.Timeout = 5 * time.Second
			transport := &trackingTransport{base: client.DefaultTransport()}
			client.Client.Transport = transport
			defer func() {
				// Close any body the function leaked so a failing test does not leave sockets behind.
				for _, body := range transport.bodies {
					_ = body.Close()
				}
				client.DefaultTransport().CloseIdleConnections()
			}()

			err = client.UseServiceVersion()
			if tc.wantErr == "" {
				if err != nil {
					t.Fatalf("unexpected version negotiation error: %v", err)
				}
				if client.Namespace != tc.wantNS || client.Version != tc.wantVer {
					t.Fatalf("version not set: namespace=%q version=%q",
						client.Namespace, client.Version)
				}
			} else if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("expected error containing %q, got %v", tc.wantErr, err)
			}
			if len(transport.bodies) != 1 {
				t.Fatalf("expected one HTTP response, got %d", len(transport.bodies))
			}
			if !transport.bodies[0].closed.Load() {
				t.Error("UseServiceVersion returned without closing the response body")
			}
		})
	}
}
