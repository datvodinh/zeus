package desktops

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func TestRoomOfNamesADesktopsRoom(t *testing.T) {
	t.Parallel()
	for key, want := range map[string]string{
		"run:r1": "screen-r1", "sandbox:m1": "screen-sandbox-m1", "host:m1": "screen-host-m1", "": "screen-", "odd:a:b": "screen-odd-a-b",
	} {
		if got := roomOf(key); got != want {
			t.Errorf("roomOf(%q) = %q, want %q", key, got, want)
		}
	}
}

func TestLiveKitNeedsAllThreeSettings(t *testing.T) {
	t.Parallel()
	full := liveKitCfg
	if !New(full, nil, nil, nil, nil).liveKit() {
		t.Fatal("LiveKit is off with a URL, a key and a secret")
	}
	for name, cut := range map[string]func(*Config){
		"no url":    func(c *Config) { c.LiveKitURL = "" },
		"no key":    func(c *Config) { c.LiveKitKey = "" },
		"no secret": func(c *Config) { c.LiveKitSecret = "" },
	} {
		c := full
		cut(&c)
		if New(c, nil, nil, nil, nil).liveKit() {
			t.Errorf("LiveKit is on with %s", name)
		}
	}
}

func parse(t *testing.T, tok, secret string) (jwt.MapClaims, error) {
	t.Helper()
	claims := jwt.MapClaims{}
	_, err := jwt.ParseWithClaims(tok, claims, func(*jwt.Token) (any, error) { return []byte(secret), nil }, jwt.WithValidMethods([]string{"HS256"}))
	return claims, err
}

func TestRoomTokenLetsAViewerOnlySubscribe(t *testing.T) {
	t.Parallel()
	s := New(liveKitCfg, nil, nil, nil, nil)
	tok, err := s.roomToken("run:r1", "viewer-a1", false)
	if err != nil {
		t.Fatal(err)
	}
	claims, err := parse(t, tok, "secret1")
	if err != nil {
		t.Fatalf("the token does not verify with the LiveKit secret: %v", err)
	}
	if claims["iss"] != "key1" || claims["sub"] != "viewer-a1" {
		t.Errorf("iss, sub = %v, %v", claims["iss"], claims["sub"])
	}
	video := claims["video"].(map[string]any)
	if video["room"] != "screen-r1" || video["roomJoin"] != true || video["canPublish"] != false || video["canSubscribe"] != true || video["canPublishData"] != false {
		t.Errorf("video grant = %v", video)
	}
	if _, ok := video["canPublishSources"]; ok {
		t.Errorf("a viewer was given sources to publish: %v", video)
	}
	exp, _ := claims.GetExpirationTime()
	if d := time.Until(exp.Time); d < 59*time.Minute || d > 61*time.Minute {
		t.Errorf("a viewer's token lasts %v, want an hour", d)
	}
}

func TestRoomTokenLetsTheComputerOnlyPublishItsScreen(t *testing.T) {
	t.Parallel()
	s := New(liveKitCfg, nil, nil, nil, nil)
	tok, err := s.roomToken("sandbox:m1", "computer-m1", true)
	if err != nil {
		t.Fatal(err)
	}
	claims, err := parse(t, tok, "secret1")
	if err != nil {
		t.Fatal(err)
	}
	video := claims["video"].(map[string]any)
	if video["room"] != "screen-sandbox-m1" || video["canPublish"] != true || video["canSubscribe"] != false || video["canPublishData"] != false {
		t.Errorf("video grant = %v", video)
	}
	if src, _ := video["canPublishSources"].([]any); len(src) != 1 || src[0] != "screen_share" {
		t.Errorf("sources = %v, want only screen_share", video["canPublishSources"])
	}
	exp, _ := claims.GetExpirationTime()
	if d := time.Until(exp.Time); d < 11*time.Hour || d > 13*time.Hour {
		t.Errorf("a computer's token lasts %v, want 12 hours", d)
	}
}

func TestRoomTokenIsSignedWithTheSecret(t *testing.T) {
	t.Parallel()
	s := New(liveKitCfg, nil, nil, nil, nil)
	tok, err := s.roomToken("run:r1", "viewer-a1", false)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := parse(t, tok, "another-secret"); err == nil {
		t.Error("the token verifies with a secret that is not the broker's")
	}
}
