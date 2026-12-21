package media

import (
	"errors"
	"net"
	"sync"

	"github.com/pion/turn/v5"
)

// realm is the TURN realm a viewer's credentials are keyed in.
const realm = "remote-desktop"

var (
	errTURNUser = errors.New("media: those TURN credentials belong to another viewer")
	errNoTURN   = errors.New("media: a viewer needs TURN credentials")
)

// relay is the embedded TURN server. It knows only the credentials the broker minted for a viewer that is in a
// session now, and relays only to the media process's public address as it is now, so it is no open relay. Its
// relayed address is loopback: only the media process itself ever sends to it.
type relay struct {
	srv *turn.Server

	mu    sync.Mutex
	users map[string][]byte // username to key
	owner map[string]string // username to "session/viewer"
}

func newRelay(conn net.PacketConn, self func() net.IP) (*relay, error) {
	loopback := net.IPv4(127, 0, 0, 1)
	r := &relay{users: map[string][]byte{}, owner: map[string]string{}}
	srv, err := turn.NewServer(turn.ServerConfig{
		Realm: realm,
		AuthHandler: func(ra *turn.RequestAttributes) (string, []byte, bool) {
			r.mu.Lock()
			defer r.mu.Unlock()
			key, ok := r.users[ra.Username]
			return ra.Username, key, ok
		},
		PacketConnConfigs: []turn.PacketConnConfig{{
			PacketConn:            conn,
			RelayAddressGenerator: &turn.RelayAddressGeneratorStatic{RelayAddress: loopback, Address: "0.0.0.0"},
			PermissionHandler:     func(_ net.Addr, peer net.IP) bool { return peer.Equal(self()) },
		}},
	})
	if err != nil {
		return nil, err
	}
	r.srv = srv
	return r, nil
}

// allow lets a viewer's credentials in until forget; a name already given to another viewer is refused.
func (r *relay) allow(owner, user, password string) error {
	if user == "" || password == "" {
		return errNoTURN
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if o, ok := r.owner[user]; ok && o != owner {
		return errTURNUser
	}
	r.users[user] = turn.GenerateAuthKey(user, realm, password)
	r.owner[user] = owner
	return nil
}

func (r *relay) forget(user string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.users, user)
	delete(r.owner, user)
}

func (r *relay) close() error { return r.srv.Close() }
