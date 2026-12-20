package media

import (
	"context"
	"errors"
	"fmt"
	"net"
	"time"

	"github.com/pion/webrtc/v4"
)

// lookEvery is how often the media process looks its host name up again.
const lookEvery = time.Minute

type lookupFunc func(ctx context.Context, host string) ([]net.IP, error)

func lookup4(ctx context.Context, host string) ([]net.IP, error) {
	return net.DefaultResolver.LookupIP(ctx, "ip4", host)
}

// public is the address apps and computers reach with the WebRTC stacks whose candidates name it: swapped whole
// when the address moves, while viewers already connected keep the stack they joined with.
type public struct {
	ip   net.IP
	apis map[string]*webrtc.API
}

// pick is the address to use after a lookup gave got: the current one while the name still gives it, so a name
// with several addresses does not flap, else its first IPv4 address; nil when it gave none.
func pick(current net.IP, got []net.IP) net.IP {
	var first net.IP
	for _, ip := range got {
		v4 := ip.To4()
		if v4 == nil {
			continue
		}
		if current != nil && v4.Equal(current) {
			return current
		}
		if first == nil {
			first = v4
		}
	}
	return first
}

// startAddress is the address to start with: ip when it is set, else what host gives now.
func startAddress(ctx context.Context, ip, host string, look lookupFunc) (net.IP, error) {
	if ip != "" {
		p := net.ParseIP(ip)
		if p == nil || p.To4() == nil {
			return nil, fmt.Errorf("public IP %q is not an IPv4 address", ip)
		}
		return p.To4(), nil
	}
	if host == "" {
		return nil, errors.New("no public address: set MEDIA_PUBLIC_HOST to the broker's host name, or MEDIA_PUBLIC_IP")
	}
	got, err := look(ctx, host)
	if err != nil {
		return nil, fmt.Errorf("public host %s: %w", host, err)
	}
	p := pick(nil, got)
	if p == nil {
		return nil, fmt.Errorf("public host %s has no IPv4 address", host)
	}
	return p, nil
}

// PublicIP is the address apps and computers reach now.
func (m *Server) PublicIP() net.IP { return m.pub.Load().ip }

func (m *Server) api(codec string) *webrtc.API { return m.pub.Load().apis[codec] }

func (m *Server) setPublic(ip net.IP) error {
	se := m.se
	if err := se.SetICEAddressRewriteRules(webrtc.ICEAddressRewriteRule{
		External: []string{ip.String()}, AsCandidateType: webrtc.ICECandidateTypeHost,
	}); err != nil {
		return err
	}
	apis := map[string]*webrtc.API{}
	for _, codec := range []string{CodecH264, CodecHEVC} {
		api, err := newAPI(codec, &se)
		if err != nil {
			return err
		}
		apis[codec] = api
	}
	m.pub.Store(&public{ip: ip, apis: apis})
	return nil
}

// Follow looks host up every interval until ctx ends, so a broker whose name moves to a new address needs no new
// setting and no restart.
func (m *Server) Follow(ctx context.Context, host string, every time.Duration, look lookupFunc) {
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			m.refresh(ctx, host, look)
		}
	}
}

// refresh moves to the address host gives now; a lookup that fails or gives no IPv4 address keeps the one it has.
func (m *Server) refresh(ctx context.Context, host string, look lookupFunc) {
	ctx, cancel := context.WithTimeout(ctx, probeWait)
	defer cancel()
	got, err := look(ctx, host)
	if err != nil {
		m.log.Warn("media: looking up the public host", "host", host, "err", err)
		return
	}
	now := m.PublicIP()
	next := pick(now, got)
	if next == nil || next.Equal(now) {
		return
	}
	if err := m.setPublic(next); err != nil {
		m.log.Error("media: moving to a new public address", "to", next, "err", err)
		return
	}
	m.log.Info("media: the public address moved", "host", host, "from", now, "to", next)
}
