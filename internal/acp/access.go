package acp

import (
	"errors"
	"strings"
)

// AccessFailure classifies explicit provider errors without storing the raw response.
func AccessFailure(err error) string {
	var rpc *RPCError
	if !errors.As(err, &rpc) {
		return ""
	}
	detail := strings.ToLower(rpc.Message + " " + string(rpc.Data))
	contains := func(phrases ...string) bool {
		for _, phrase := range phrases {
			if strings.Contains(detail, phrase) {
				return true
			}
		}
		return false
	}
	switch {
	case rpc.Code == 401 || contains("authentication required", "auth_required", "not logged in", "please log in", "invalid_api_key", "unauthorized"):
		return "sign_in"
	case rpc.Code == 402 || contains("payment required", "credit balance is too low", "insufficient credits", "out of credits",
		"billing is disabled", "billing_not_active", "subscription required", "requires a paid", "no active subscription"):
		return "billing"
	case contains("insufficient_quota", "quota exceeded", "exceeded your current quota", "usage limit reached", "you've hit your usage limit",
		"usage_limit_reached", "quota exhausted", "usage limit has been reached"):
		return "quota"
	case rpc.Code == 429 || contains("rate limit", "rate_limit", "too many requests"):
		return "rate_limit"
	}
	return ""
}
