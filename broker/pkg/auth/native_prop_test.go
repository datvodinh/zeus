package auth

import (
	"testing"

	"pgregory.net/rapid"
)

// Bug: "Sign In with Passkey" failed with "sign in first" where the system refuses the native passkey: the
// broker's passkey page needed the app's session through a ticket, which a signed-out owner doesn't have (PR 22,
// 8ca6c45). The fix opened the page without a ticket for a first-factor sign-in only.
// Property: for any mode and ticket, the page opens without redeeming a ticket only for a sign-in that brings
// none. Step-up, adding a passkey and any unknown mode never get in without one.
func TestOnlySignInOpensWithoutATicket(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		mode := rapid.OneOf(rapid.SampledFrom([]string{"login", "stepup", "register", "", "Login", "login "}), rapid.String()).Draw(t, "mode")
		ticket := rapid.OneOf(rapid.Just(""), rapid.StringMatching(`[A-Za-z0-9_-]{1,32}`)).Draw(t, "ticket")
		open := !pageTakesTicket(mode, ticket)
		if open != (mode == "login" && ticket == "") {
			t.Fatalf("mode %q, ticket %q: opens without a ticket = %v", mode, ticket, open)
		}
	})
}
