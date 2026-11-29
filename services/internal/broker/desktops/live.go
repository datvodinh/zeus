package desktops

import (
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func (s *Service) liveKit() bool {
	return s.cfg.LiveKitURL != "" && s.cfg.LiveKitKey != "" && s.cfg.LiveKitSecret != ""
}

// roomOf is a desktop's LiveKit room: screen-<run> for an agent's, screen-sandbox-<machine> for a standing one.
func roomOf(key string) string {
	if run, ok := strings.CutPrefix(key, "run:"); ok {
		return "screen-" + run
	}
	return "screen-" + strings.ReplaceAll(key, ":", "-")
}

// roomToken is a LiveKit access token for one desktop's screen room: the computer may only publish, a viewer may only
// subscribe. Input never goes through LiveKit; it stays on the broker socket.
func (s *Service) roomToken(key, identity string, publish bool) (string, error) {
	now := time.Now()
	ttl := time.Hour
	if publish {
		ttl = 12 * time.Hour
	}
	video := map[string]any{
		"room": roomOf(key), "roomJoin": true,
		"canPublish": publish, "canSubscribe": !publish, "canPublishData": false,
	}
	if publish {
		video["canPublishSources"] = []string{"screen_share"}
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"iss": s.cfg.LiveKitKey, "sub": identity, "nbf": now.Add(-time.Minute).Unix(), "exp": now.Add(ttl).Unix(),
		"video": video,
	}).SignedString([]byte(s.cfg.LiveKitSecret))
}
