package service

import (
	"errors"
	"net/url"
	"strings"
)

var ErrUnauthorizedOAuthRedirect = errors.New("unauthorized redirect")

// OAuthFrontendURL validates requested destinations and returns the configured frontend.
func OAuthFrontendURL(configured string, requested ...string) (*url.URL, error) {
	frontend, err := url.Parse(configured)
	if err != nil || (frontend.Scheme != "https" && frontend.Scheme != "http") ||
		frontend.Hostname() == "" || frontend.User != nil || frontend.Fragment != "" {
		return nil, ErrUnauthorizedOAuthRedirect
	}
	for _, destination := range requested {
		if destination != "" && !strings.EqualFold(strings.TrimRight(destination, "/"), strings.TrimRight(configured, "/")) {
			return nil, ErrUnauthorizedOAuthRedirect
		}
	}
	return frontend, nil
}
