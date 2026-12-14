package vault

import "testing"

func TestFormerNamesAreOnlyTheRowsOwn(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ kind, name, as, want string }{
		{"secret", "STRIPE", "secret/STRIPE/dev", "secret/STRIPE/dev"},
		{"secret", "STRIPE_PROD", "secret/STRIPE/prod", "secret/STRIPE/prod"},
		{"secret", "STRIPE_STAGING", "secret/STRIPE/staging", "secret/STRIPE/staging"},
		{"github_token", "github", "github_token/github/", "github_token/github/"},
		{"secret", "STRIPE_PROD", "secret/STRIPE/dev", ""},
		{"secret", "OTHER", "secret/STRIPE/prod", ""},
		{"ssh_key", "STRIPE", "secret/STRIPE/dev", ""},
		{"secret", "STRIPE", "", ""},
	} {
		if got := former(c.kind, c.name, c.as); got != c.want {
			t.Errorf("former(%s, %s, %s) = %q, want %q", c.kind, c.name, c.as, got, c.want)
		}
	}
	if got := formerValue("connection", "db", "KEY", "connection/db/dev/KEY"); got != "connection/db/dev/KEY" {
		t.Errorf("formerValue = %q", got)
	}
	if got := formerValue("connection", "db", "KEY", "connection/db/dev/OTHER"); got != "" {
		t.Errorf("formerValue of another key = %q", got)
	}
}

// One kind (migration control/00002): a value moved from an old kind into a connection opens under what it was sealed
// as, for that connection and the variable its old name spells only.
func TestAMovedValueOpensOnlyInTheConnectionItWasMovedTo(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ name, key, as, want string }{
		{"deploy/token", "DEPLOY_TOKEN", "env_var/deploy/token", "env_var/deploy/token"},
		{"stripe_SECRET", "STRIPE", "secret/stripe", "secret/stripe"},
		{"box", "BOX", "ssh_key/box", "ssh_key/box"},
		{"shop", "SHOP", "login/shop", "login/shop"},
		{"other", "STRIPE", "secret/stripe", ""},
		{"stripe", "OTHER", "secret/stripe", ""},
		{"stripe", "STRIPE", "connection/stripe", ""},
		{"stripe", "STRIPE", "github_token/stripe", ""},
	} {
		if got := formerValue("connection", c.name, c.key, c.as); got != c.want {
			t.Errorf("formerValue(%s, %s, %s) = %q, want %q", c.name, c.key, c.as, got, c.want)
		}
		if got := former("connection", c.name, c.as); (got != "") != (c.want != "" || (c.key == "OTHER" && c.name == "stripe")) {
			t.Errorf("former(%s, %s) = %q", c.name, c.as, got)
		}
	}
	if got := formerValue("secret", "deploy/token", "DEPLOY_TOKEN", "env_var/deploy/token"); got != "" {
		t.Errorf("a row that is not a connection took a moved name: %q", got)
	}
}
