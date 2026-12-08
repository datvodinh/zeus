// Package push sends notifications to the native apps through APNs with a token-based (.p8) key.
// The key file is read once and never leaves the broker.
package push

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// ErrGone means APNs no longer knows the device token: drop it.
var ErrGone = errors.New("device token is no longer valid")

// APNs signs requests with the provider token and posts them over HTTP/2.
type APNs struct {
	key    *ecdsa.PrivateKey
	keyID  string
	teamID string
	// url overrides both Apple hosts (tests).
	url    string
	client *http.Client

	mu     sync.Mutex
	token  string
	issued time.Time
}

// New reads the .p8 key. It returns nil without a key file, and the broker sends no pushes.
func New(keyFile, keyID, teamID, url string) (*APNs, error) {
	if keyFile == "" || keyID == "" || teamID == "" {
		return nil, nil
	}
	b, err := os.ReadFile(keyFile)
	if err != nil {
		return nil, err
	}
	blk, _ := pem.Decode(b)
	if blk == nil {
		return nil, errors.New("apns: the key file is not PEM")
	}
	k, err := x509.ParsePKCS8PrivateKey(blk.Bytes)
	if err != nil {
		return nil, err
	}
	ek, ok := k.(*ecdsa.PrivateKey)
	if !ok {
		return nil, errors.New("apns: the key is not an EC key")
	}
	return &APNs{key: ek, keyID: keyID, teamID: teamID, url: strings.TrimRight(url, "/"), client: &http.Client{Timeout: 15 * time.Second}}, nil
}

// bearer is the provider token; Apple wants a fresh one at most hourly and at least every 20 minutes.
func (a *APNs) bearer() (string, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.token != "" && time.Since(a.issued) < 40*time.Minute {
		return a.token, nil
	}
	t := jwt.NewWithClaims(jwt.SigningMethodES256, jwt.MapClaims{"iss": a.teamID, "iat": time.Now().Unix()})
	t.Header["kid"] = a.keyID
	s, err := t.SignedString(a.key)
	if err != nil {
		return "", err
	}
	a.token, a.issued = s, time.Now()
	return s, nil
}

// Message is one push.
type Message struct {
	Token   string
	Topic   string
	Sandbox bool
	// alert | background | liveactivity
	Type     string
	Priority int
	// CollapseID replaces an earlier push with the same id.
	CollapseID string
	Payload    any
}

// Send posts one push. ErrGone means the token should be dropped.
func (a *APNs) Send(ctx context.Context, m Message) error {
	base := "https://api.push.apple.com"
	if m.Sandbox {
		base = "https://api.sandbox.push.apple.com"
	}
	if a.url != "" {
		base = a.url
	}
	body, err := json.Marshal(m.Payload)
	if err != nil {
		return err
	}
	tok, err := a.bearer()
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, base+"/3/device/"+m.Token, bytes.NewReader(body))
	if err != nil {
		return err
	}
	typ := m.Type
	if typ == "" {
		typ = "alert"
	}
	pri := m.Priority
	if pri == 0 {
		pri = 10
	}
	req.Header.Set("Authorization", "bearer "+tok)
	req.Header.Set("Apns-Topic", m.Topic)
	req.Header.Set("Apns-Push-Type", typ)
	req.Header.Set("Apns-Priority", strconv.Itoa(pri))
	if m.CollapseID != "" {
		req.Header.Set("Apns-Collapse-Id", m.CollapseID)
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := a.client.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode == http.StatusOK {
		return nil
	}
	var why struct {
		Reason string `json:"reason"`
	}
	_ = json.NewDecoder(res.Body).Decode(&why)
	if res.StatusCode == http.StatusGone || why.Reason == "BadDeviceToken" || why.Reason == "Unregistered" || why.Reason == "DeviceTokenNotForTopic" {
		return ErrGone
	}
	return fmt.Errorf("apns: %d %s", res.StatusCode, why.Reason)
}
