package pigusage

import (
	"encoding/json"
	"regexp"
	"strings"
)

// refused finds the token server's no in pig's error text; a network failure
// has no such status.
var refused = regexp.MustCompile(`\b40[013]\b|invalid_grant`)

// TokenFromAuth reads pig's answer to GetModelAuth (raw, err) for one login.
// A dead login is ErrSignIn. Any other failure is errNoToken, a fixed text:
// pig's own words are never kept.
func TokenFromAuth(raw []byte, err error) (string, error) {
	if err != nil {
		return "", errNoToken
	}
	var a struct {
		OK      bool              `json:"ok"`
		APIKey  string            `json:"apiKey"`
		Headers map[string]string `json:"headers"`
		Error   string            `json:"error"`
	}
	if json.Unmarshal(raw, &a) != nil {
		return "", errNoToken
	}
	if a.APIKey != "" {
		return a.APIKey, nil
	}
	for k, v := range a.Headers {
		if strings.EqualFold(k, "authorization") {
			return strings.TrimPrefix(v, "Bearer "), nil
		}
	}
	if a.Error != "" && !refused.MatchString(a.Error) {
		return "", errNoToken
	}
	return "", ErrSignIn
}
