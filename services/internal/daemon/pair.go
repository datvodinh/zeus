package daemon

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/coder/websocket"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/common"
	"example.com/app/services/internal/common/wire"
)

// Pair redeems a setup code ("CODE#fingerprint") at the broker's daemon URL and waits for your approval in the Inbox.
func Pair(ctx context.Context, st *State, daemonURL, code string, facts *pb.Machine, out func(string)) error {
	_, fp, ok := strings.Cut(code, "#")
	if !ok || fp == "" {
		return errors.New("the setup code needs its #fingerprint part; copy the whole command from the app")
	}
	// No CA yet: trust the server only if its chain includes the CA whose fingerprint came with the code.
	// The server name says which workspace's certificate the broker answers with.
	tc := &tls.Config{MinVersion: tls.VersionTLS13, ServerName: common.ServerName(fp), InsecureSkipVerify: true, //nolint:gosec // verified below by pinned fingerprint
		VerifyConnection: func(cs tls.ConnectionState) error {
			if len(cs.PeerCertificates) == 0 {
				return errors.New("the broker sent no certificate")
			}
			for _, c := range cs.PeerCertificates[1:] {
				if fingerprint(c.Raw) == strings.ToLower(fp) {
					return verifyChain(cs.PeerCertificates[0].Raw, c.Raw)
				}
			}
			return errors.New("the broker's certificate does not match the setup code; check the URL")
		}}
	ws, _, err := websocket.Dial(ctx, wsURL(daemonURL)+"/v1/pair", &websocket.DialOptions{HTTPClient: &http.Client{Transport: &http.Transport{TLSClientConfig: tc}, Timeout: 0}}) //nolint:bodyclose // the websocket owns the response body
	if err != nil {
		return fmt.Errorf("reach the broker: %w", err)
	}
	conn := wire.New(ws)
	nonce := make(chan string, 1)
	conn.OnEvent = func(_ context.Context, ev *pb.Event) {
		if c := ev.GetChallenge(); c != nil {
			select {
			case nonce <- c.Nonce:
			default:
			}
		}
	}
	go func() { _ = conn.Serve(ctx) }()
	defer conn.Close("done")
	if _, err := conn.Call(ctx, &pb.Request{Params: &pb.Request_PairJoin{PairJoin: &pb.PairJoin{Code: code, PublicKey: st.publicKey(), Facts: facts}}}); err != nil {
		return err
	}
	var n string
	select {
	case n = <-nonce:
	case <-time.After(30 * time.Second):
		return errors.New("the broker did not send a challenge")
	}
	out("Waiting for you to approve this computer in the Inbox…")
	res, err := conn.Call(ctx, &pb.Request{Params: &pb.Request_PairProve{PairProve: &pb.PairProve{Signature: st.sign(n)}}})
	if err != nil {
		return err
	}
	pr := res.GetPairResult()
	if pr == nil {
		return errors.New("no pairing result")
	}
	st.MachineID, st.DaemonURL = pr.MachineId, pr.DaemonUrl
	if st.DaemonURL == "" {
		st.DaemonURL = daemonURL
	}
	if err := st.save(pr.CertPem, pr.CaPem); err != nil {
		return err
	}
	out("Paired as " + pr.MachineId + ". Version " + common.Version + ".")
	return nil
}

func verifyChain(leafDER, caDER []byte) error {
	ca, err := x509.ParseCertificate(caDER)
	if err != nil {
		return err
	}
	leaf, err := x509.ParseCertificate(leafDER)
	if err != nil {
		return err
	}
	pool := x509.NewCertPool()
	pool.AddCert(ca)
	_, err = leaf.Verify(x509.VerifyOptions{Roots: pool})
	return err
}

func wsURL(u string) string {
	u = strings.TrimRight(u, "/")
	if r, ok := strings.CutPrefix(u, "https://"); ok {
		return "wss://" + r
	}
	if r, ok := strings.CutPrefix(u, "http://"); ok {
		return "ws://" + r
	}
	return u
}
