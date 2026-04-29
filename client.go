package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"regexp"
	"strings"

	fhttp "github.com/bogdanfinn/fhttp"
	tls_client "github.com/bogdanfinn/tls-client"
	"github.com/bogdanfinn/tls-client/profiles"
)

const (
	appID   = "238260118697367"
	gqlPath = "/api/graphql"
	ua      = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0.0.0 Safari/537.36"
)

var reLSD = regexp.MustCompile(`"LSD",\[\],\{"token":"([^"]+)"`)

type session struct {
	client  tls_client.HttpClient
	lsd     string
	baseURL string // e.g. "https://www.threads.com" after redirect
}

func newSession() (*session, error) {
	jar := tls_client.NewCookieJar()
	opts := []tls_client.HttpClientOption{
		tls_client.WithClientProfile(profiles.Chrome_124),
		tls_client.WithTimeoutSeconds(15),
		tls_client.WithCookieJar(jar),
		tls_client.WithNotFollowRedirects(),
	}
	client, err := tls_client.NewHttpClient(tls_client.NewNoopLogger(), opts...)
	if err != nil {
		return nil, err
	}
	return &session{client: client, baseURL: "https://www.threads.net"}, nil
}

func (s *session) get(pageURL string) (string, error) {
	req, err := fhttp.NewRequest(fhttp.MethodGet, pageURL, nil)
	if err != nil {
		return "", err
	}
	req.Header = fhttp.Header{
		"user-agent":      {ua},
		"accept":          {"text/html,application/xhtml+xml,application/xml;q=0.9,image/avif,image/webp,*/*;q=0.8"},
		"accept-language": {"ko-KR,ko;q=0.9,en-US;q=0.8,en;q=0.7"},
		"sec-fetch-dest":  {"document"},
		"sec-fetch-mode":  {"navigate"},
		"sec-fetch-site":  {"none"},
		fhttp.HeaderOrderKey: {
			"user-agent", "accept", "accept-language",
			"sec-fetch-dest", "sec-fetch-mode", "sec-fetch-site",
		},
	}
	resp, err := s.client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode == 301 || resp.StatusCode == 302 || resp.StatusCode == 307 || resp.StatusCode == 308 {
		loc := resp.Header.Get("Location")
		if loc != "" {
			// Update baseURL to the redirect target's origin
			if u, err2 := url.Parse(loc); err2 == nil {
				s.baseURL = u.Scheme + "://" + u.Host
			}
			return s.get(loc)
		}
	}
	if resp.StatusCode != 200 {
		return "", fmt.Errorf("HTTP %d: %s", resp.StatusCode, pageURL)
	}
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func (s *session) fetchUserPage(username string) (string, error) {
	// Use threads.com directly to avoid redirect domain mismatch
	html, err := s.get("https://www.threads.com/@" + username)
	if err != nil {
		return "", err
	}
	m := reLSD.FindStringSubmatch(html)
	if m == nil {
		return "", fmt.Errorf("LSD 토큰을 찾을 수 없습니다 (@%s)", username)
	}
	s.lsd = m[1]
	s.baseURL = "https://www.threads.com"
	return html, nil
}

func (s *session) fetchPostPage(username, code string) (string, error) {
	html, err := s.get(fmt.Sprintf("https://www.threads.com/@%s/post/%s", username, code))
	if err != nil {
		return "", err
	}
	if m := reLSD.FindStringSubmatch(html); m != nil {
		s.lsd = m[1]
	}
	s.baseURL = "https://www.threads.com"
	return html, nil
}

func (s *session) csrfToken() string {
	u, _ := url.Parse(s.baseURL)
	for _, c := range s.client.GetCookies(u) {
		if c.Name == "csrftoken" {
			return c.Value
		}
	}
	return s.lsd
}

func (s *session) graphql(docID string, variables map[string]any) (map[string]any, error) {
	vars, _ := json.Marshal(variables)
	form := url.Values{
		"lsd":       {s.lsd},
		"variables": {string(vars)},
		"doc_id":    {docID},
	}

	gqlURL := s.baseURL + gqlPath
	req, err := fhttp.NewRequest(fhttp.MethodPost, gqlURL, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, err
	}
	csrf := s.csrfToken()
	req.Header = fhttp.Header{
		"accept":              {"*/*"},
		"accept-language":     {"ko-KR,ko;q=0.9,en-US;q=0.8,en;q=0.7"},
		"content-type":        {"application/x-www-form-urlencoded"},
		"origin":              {s.baseURL},
		"referer":             {s.baseURL + "/"},
		"sec-ch-ua":           {`"Chromium";v="124", "Google Chrome";v="124", "Not-A.Brand";v="99"`},
		"sec-ch-ua-mobile":    {"?0"},
		"sec-ch-ua-platform":  {`"macOS"`},
		"sec-fetch-dest":      {"empty"},
		"sec-fetch-mode":      {"cors"},
		"sec-fetch-site":      {"same-origin"},
		"user-agent":          {ua},
		"x-csrftoken":         {csrf},
		"x-fb-lsd":            {s.lsd},
		"x-ig-app-id":         {appID},
		fhttp.HeaderOrderKey: {
			"accept", "accept-language", "content-type", "origin", "referer",
			"sec-ch-ua", "sec-ch-ua-mobile", "sec-ch-ua-platform",
			"sec-fetch-dest", "sec-fetch-mode", "sec-fetch-site",
			"user-agent", "x-csrftoken", "x-fb-lsd", "x-ig-app-id",
		},
	}

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		b, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("GraphQL HTTP %d (앞 100바이트: %q)", resp.StatusCode, truncate(string(b), 100))
	}
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	var result map[string]any
	if err := json.Unmarshal(b, &result); err != nil {
		return nil, fmt.Errorf("GraphQL JSON 파싱 실패 (앞 100바이트: %q): %w", truncate(string(b), 100), err)
	}
	if errs, ok := result["errors"]; ok {
		if arr, ok := errs.([]any); ok && len(arr) > 0 {
			if e, ok := arr[0].(map[string]any); ok {
				return nil, fmt.Errorf("GraphQL 오류: %v", e["message"])
			}
		}
	}
	return result, nil
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n]
}
