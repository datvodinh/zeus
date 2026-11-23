package broker

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func (s *Server) liveKit() bool {
	return s.cfg.LiveKitURL != "" && s.cfg.LiveKitKey != "" && s.cfg.LiveKitSecret != ""
}

func roomOf(run string) string { return "screen-" + run }

// roomToken is a LiveKit access token for one run's screen room: the computer may only publish, a viewer may only
// subscribe. Input never goes through LiveKit; it stays on the broker socket.
func (s *Server) roomToken(run, identity string, publish bool) (string, error) {
	now := time.Now()
	ttl := time.Hour
	if publish {
		ttl = 12 * time.Hour
	}
	video := map[string]any{
		"room": roomOf(run), "roomJoin": true,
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
