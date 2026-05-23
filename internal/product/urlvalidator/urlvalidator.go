// Package urlvalidator enforces URL rules for product media endpoints.
//
// Rules (documented in README):
//   - Scheme must be http or https
//   - Must parse as a valid absolute URL with a non-empty host
//   - Maximum 2 048 characters per URL
//   - Maximum 20 URLs per array per request
package urlvalidator

import (
	"fmt"
	"net/url"
	"strings"
)

const (
	MaxURLLength    = 2048
	MaxURLsPerArray = 20
)

// ValidateURL returns a non-nil error if s is not an acceptable media URL.
func ValidateURL(s string) error {
	if strings.TrimSpace(s) == "" {
		return fmt.Errorf("URL must not be empty")
	}
	if len(s) > MaxURLLength {
		return fmt.Errorf("URL exceeds maximum length of %d characters", MaxURLLength)
	}
	u, err := url.ParseRequestURI(s)
	if err != nil {
		return fmt.Errorf("invalid URL %q: %w", s, err)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return fmt.Errorf("URL %q must use http or https scheme", s)
	}
	if u.Host == "" {
		return fmt.Errorf("URL %q must have a host", s)
	}
	return nil
}

// ValidateURLSlice validates every URL in urls and enforces MaxURLsPerArray.
// fieldName is used in error messages (e.g. "image_urls").
func ValidateURLSlice(urls []string, fieldName string) error {
	if len(urls) > MaxURLsPerArray {
		return fmt.Errorf("%s: maximum %d URLs per request, got %d",
			fieldName, MaxURLsPerArray, len(urls))
	}
	for i, u := range urls {
		if err := ValidateURL(u); err != nil {
			return fmt.Errorf("%s[%d]: %w", fieldName, i, err)
		}
	}
	return nil
}