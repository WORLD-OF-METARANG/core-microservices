package service

import (
	"errors"
	"net/url"
	"strings"
)

var ErrUnauthorizedOAuthRedirect = errors.New("unauthorized redirect")

func parseOAuthRedirectURL(raw string) (*url.URL, error) {
	target, err := url.Parse(raw)
	if err != nil || (target.Scheme != "https" && target.Scheme != "http") ||
		target.Hostname() == "" || target.User != nil || target.Fragment != "" {
		return nil, ErrUnauthorizedOAuthRedirect
	}
	return target, nil
}

// OAuthFrontendURL validates every requested destination and returns the first
// non-empty request, defaulting to the first configured frontend.
func OAuthFrontendURL(configured string, requested ...string) (*url.URL, error) {
	allowed := make(map[string]*url.URL)
	var fallback *url.URL
	for entry := range strings.SplitSeq(configured, ",") {
		entry = strings.TrimSpace(entry)
		frontend, err := parseOAuthRedirectURL(entry)
		if err != nil {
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
