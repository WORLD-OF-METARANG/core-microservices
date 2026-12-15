package service

import (
	"errors"
	"net/url"
	"strings"
)

var ErrUnauthorizedOAuthRedirect = errors.New("unauthorized redirect")

// OAuthFrontendURL validates every requested destination and returns the first
// non-empty request, defaulting to the first configured frontend.
func OAuthFrontendURL(configured string, requested ...string) (*url.URL, error) {
	allowed := make(map[string]*url.URL)
	var fallback *url.URL
	for entry := range strings.SplitSeq(configured, ",") {
		entry = strings.TrimSpace(entry)
		frontend, err := url.Parse(entry)
		if err != nil || (frontend.Scheme != "https" && frontend.Scheme != "http") ||
			frontend.Hostname() == "" || frontend.User != nil || frontend.Fragment != "" {
			return nil, ErrUnauthorizedOAuthRedirect
		}
		allowed[entry] = frontend
		if fallback == nil {
			fallback = frontend
		}
	}
	var selected *url.URL
	for _, destination := range requested {
		if destination == "" {
			continue
		}
		frontend, ok := allowed[destination]
		if !ok {
			return nil, ErrUnauthorizedOAuthRedirect
		}
		if selected == nil {
			selected = frontend
		}
	}
	if selected == nil {
		selected = fallback
	}
	return selected, nil
}
