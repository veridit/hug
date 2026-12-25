package pigusage

import (
	"errors"
	"net/http"
)

var (
	ErrSignIn   = errors.New("needs sign-in")
	errNoAnswer = errors.New("no answer")
	errNoToken  = errors.New("no token from pig")
)

var hosts = map[string]string{}

func (r *Reader) host(login string) string { return "" }

var _ = http.StatusOK
