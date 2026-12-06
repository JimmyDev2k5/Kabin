package acp

import (
	"errors"
	"fmt"
	"testing"
)

func TestAccessFailureUsesExplicitProviderErrors(t *testing.T) {
	cases := []struct {
		err  error
		want string
	}{
		{&RPCError{Code: 402, Message: "Payment required"}, "billing"},
		{&RPCError{Code: -32603, Message: "Internal error", Data: []byte(`{"error":{"code":"insufficient_quota"}}`)}, "quota"},
		{&RPCError{Code: 429, Message: "Too many requests"}, "rate_limit"},
		{fmt.Errorf("initialize: %w", &RPCError{Code: -32000, Message: "Authentication required"}), "sign_in"},
		{&RPCError{Code: -32602, Message: "Invalid params"}, ""},
		{errors.New("repository named out of credits"), ""},
	}
	for _, tc := range cases {
		if actual := AccessFailure(tc.err); actual != tc.want {
			t.Errorf("AccessFailure(%v) = %q, want %q", tc.err, actual, tc.want)
		}
	}
}
