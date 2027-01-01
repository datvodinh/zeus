package daemon

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/coder/websocket"

	"example.com/app/shared/common"
	"example.com/app/shared/common/reach"
	"example.com/app/shared/common/wire"
	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/utils/keystore"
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
	ws, _, err := websocket.Dial(ctx, reach.SocketURL(daemonURL)+"/v1/pair", &websocket.DialOptions{HTTPClient: &http.Client{Transport: reach.Transport(daemonURL, tc), Timeout: 0}}) //nolint:bodyclose // the websocket owns the response body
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
	join := func() error {
		_, err := conn.Call(ctx, &pb.Request{Params: &pb.Request_PairJoin{PairJoin: &pb.PairJoin{Code: code, PublicKey: st.publicKey(), Facts: facts}}})
		return err
	}
	err = join()
	// Removed from this broker before: its key stays out for good, so it joins as a new computer. The last key is
	// written over only once you approved the new one.
	we, _ := errors.AsType[*wire.Error](err)
	renewed := we != nil && we.Reason == "removed"
	if renewed {
		if st.key, err = keystore.NewKey(); err != nil {
			return err
		}
		err = join()
	}
	if err != nil {
		return err
	}
	var n string
	select {
	case n = <-nonce:
	case <-time.After(30 * time.Second):
		return errors.New("the broker did not send a challenge")
	}
	key, _ := base64.StdEncoding.DecodeString(st.publicKey())
	out("Waiting for you to approve this machine in the Inbox. Fingerprint " + common.MachineFingerprint(key) + ": check the card shows the same.")
	res, err := conn.Call(ctx, &pb.Request{Params: &pb.Request_PairProve{PairProve: &pb.PairProve{Signature: st.sign(n)}}})
	if err != nil {
		return err
	}
	pr := res.GetPairResult()
	if pr == nil {
		return errors.New("no pairing result")
	}
	if renewed {
		if err := keystore.Replace(st.Dir, st.key); err != nil {
			return err
		}
	}
	st.MachineID, st.DaemonURL, st.Removed = pr.MachineId, pr.DaemonUrl, false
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
