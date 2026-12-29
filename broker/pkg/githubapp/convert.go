package githubapp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// created is the App GitHub made, and whose it is. Only the App that signs people in keeps its client secret, and no
// App keeps the webhook secret of the answer: the broker takes no webhook.
type created struct {
	ID       int64
	Slug     string
	Owner    Account
	PEM      []byte
	ClientID string
	Secret   string
}

// Account is a GitHub account: its number, which never changes, and its name.
type Account struct {
	ID    int64  `json:"id"`
	Login string `json:"login"`
	Type  string `json:"type"`
}

var slugRE = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,99}$`)

// convert exchanges GitHub's one-use code for the App's id and private key.
func convert(ctx context.Context, apiURL, code string) (created, error) {
	api := strings.TrimRight(apiURL, "/")
	if api == "" {
		api = "https://api.github.com"
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, api+"/app-manifests/"+url.PathEscape(code)+"/conversions", http.NoBody)
	if err != nil {
		return created{}, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-Github-Api-Version", "2022-11-28")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return created{}, fmt.Errorf("asking GitHub for the App: %w", err)
	}
	defer func() { _ = res.Body.Close() }()
	body, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if err != nil {
		return created{}, err
	}
	if res.StatusCode != http.StatusCreated && res.StatusCode != http.StatusOK {
		var e struct {
			Message string `json:"message"`
		}
		_ = json.Unmarshal(body, &e)
		return created{}, fmt.Errorf("GitHub refused the App's code (%s): %s", res.Status, e.Message)
	}
	var out struct {
		ID       int64   `json:"id"`
		Slug     string  `json:"slug"`
		PEM      string  `json:"pem"`
		Owner    Account `json:"owner"`
		ClientID string  `json:"client_id"`
		Secret   string  `json:"client_secret"`
	}
	// The error of a body that does not parse would quote it, key and all.
	if json.Unmarshal(body, &out) != nil {
		return created{}, errors.New("GitHub's answer for the App did not parse")
	}
	if out.ID <= 0 || !slugRE.MatchString(out.Slug) {
		return created{}, errors.New("GitHub's answer for the App has no id or slug")
	}
	if _, err := jwt.ParseRSAPrivateKeyFromPEM([]byte(out.PEM)); err != nil {
		return created{}, errors.New("GitHub's answer for the App has no private key the broker can use")
	}
	return created{ID: out.ID, Slug: out.Slug, Owner: out.Owner, PEM: []byte(out.PEM), ClientID: out.ClientID, Secret: out.Secret}, nil
}
