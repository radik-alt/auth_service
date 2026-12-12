package handler

import (
	"errors"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"

	"github.com/radik-alt/auth_service/auth/internal/service"
)

var loginsTotal = promauto.NewCounterVec(prometheus.CounterOpts{
	Name: "auth_logins_total",
	Help: "Number of login attempts by result.",
}, []string{"result"})

func loginResult(err error) string {
	switch {
	case err == nil:
		return "success"
	case errors.Is(err, service.ErrInvalidCredentials):
		return "invalid_credentials"
	case errors.Is(err, service.ErrUserBlocked):
		return "blocked"
	}
	return "error"
}
