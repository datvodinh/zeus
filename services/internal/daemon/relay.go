package daemon

import (
	"context"
	"crypto/ed25519"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"time"

	"google.golang.org/protobuf/proto"

	pb "example.com/app/services/gen/protocolv1"
	common "example.com/app/services/internal/common"
	"example.com/app/services/internal/common/relaytoken"
	"example.com/app/services/internal/common/who"
	"example.com/app/services/internal/common/wire"
)

// relayed answers calls an app makes to this computer through the broker's relay (ADR 0007). The broker is only
// the road: each call carries a token signed with the CA key this computer pinned at pairing, naming this computer
// and the call's exact bytes, and each token is answered once.
type relayed struct {
	mu   sync.Mutex
	seen map[string]int64
}

// caCert is the broker CA's certificate, pinned at pairing.
func (s *State) caCert() (*x509.Certificate, error) {
	b, err := os.ReadFile(filepath.Join(s.Dir, "ca.pem"))
	if err != nil {
		return nil, err
	}
	blk, _ := pem.Decode(b)
	if blk == nil {
		return nil, errors.New("ca.pem is not PEM")
	}
	return x509.ParseCertificate(blk.Bytes)
}

// caKey is the broker CA's public key.
func (s *State) caKey() (ed25519.PublicKey, error) {
	c, err := s.caCert()
	if err != nil {
		return nil, err
	}
	pub, ok := c.PublicKey.(ed25519.PublicKey)
	if !ok {
		return nil, errors.New("the broker CA key is not Ed25519")
	}
	return pub, nil
}

// once records a token's id until it runs out, and says whether this is the first time it is seen.
func (r *relayed) once(c relaytoken.Claims, now time.Time) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.seen == nil {
		r.seen = map[string]int64{}
	}
	for id, exp := range r.seen {
		if exp < now.UnixMilli() {
			delete(r.seen, id)
		}
	}
	if _, dup := r.seen[c.ID]; dup {
		return false
	}
	r.seen[c.ID] = c.ExpMs
	return true
}

// relay checks one relayed call and answers it.
func (d *Daemon) relay(ctx context.Context, conn *wire.Conn, req *pb.RelayRequest) {
	reply := &pb.RelayReply{Id: req.Id}
	res, err := d.relayCall(ctx, req)
	if err != nil {
		reply.ErrorCode, reply.ErrorMessage = "forbidden", err.Error()
		if we, ok := errors.AsType[*wire.Error](err); ok {
			reply.ErrorCode, reply.ErrorMessage = we.Code, we.Message
		}
		d.log.Warn("relayed call refused", "err", err)
	} else {
		reply.Result = res
	}
	if _, err := conn.Call(ctx, &pb.Request{Params: &pb.Request_RelayReply{RelayReply: reply}}); err != nil {
		d.log.Warn("relay reply", "err", err)
	}
}

// checkToken says whether the broker CA signed this token for this computer and these exact bytes, and takes each
// token once.
func (d *Daemon) checkToken(token string, call []byte) (relaytoken.Claims, error) {
	pub, err := d.st.caKey()
	if err != nil {
		return relaytoken.Claims{}, err
	}
	claims, err := relaytoken.Verify(pub, token)
	if err != nil {
		return claims, err
	}
	now := time.Now()
	if err := claims.Check(d.st.MachineID, call, now); err != nil {
		return claims, err
	}
	if !d.relayed.once(claims, now) {
		return claims, errors.New("the relay token was used before")
	}
	return claims, nil
}

func (d *Daemon) relayCall(ctx context.Context, req *pb.RelayRequest) (*pb.RelayResult, error) {
	claims, err := d.checkToken(req.Token, req.Call)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	var call pb.RelayCall
	if err := proto.Unmarshal(req.Call, &call); err != nil {
		return nil, wire.Errf("bad_request", "the call does not parse")
	}
	if call.Project != claims.Project {
		return nil, errors.New("the relay token is for another project")
	}
	// A relayed call for a project means this computer hosts it: its records are needed from here on.
	d.records.Ensure(d.logins.Life())
	switch call.Call.(type) {
	case *pb.RelayCall_HostInfo:
		return &pb.RelayResult{Result: &pb.RelayResult_HostInfo{HostInfo: &pb.HostInfo{
			Machine: d.st.MachineID, Version: common.Version, Harnesses: d.Facts().Harnesses,
			Turns: int32(d.coord.Count()), HasHome: d.coord.HasHome(), AtMs: now.UnixMilli(), Records: d.records.Info(),
		}}}, nil
	case *pb.RelayCall_Request:
		return d.relayedRequest(ctx, claims, &call)
	default:
		return nil, wire.Errf("bad_request", "this computer does not know that call")
	}
}

// relayedRequest answers an app's own request about a project whose records are here.
func (d *Daemon) relayedRequest(ctx context.Context, claims relaytoken.Claims, call *pb.RelayCall) (*pb.RelayResult, error) {
	req := &pb.Request{}
	if err := proto.Unmarshal(call.GetRequest(), req); err != nil {
		return nil, wire.Errf("bad_request", "the request does not parse")
	}
	res, err := d.host.Request(ctx, who.Identity{UserID: claims.User, Name: call.UserName}, req)
	if err != nil {
		return nil, err
	}
	body, err := proto.Marshal(res)
	if err != nil {
		return nil, err
	}
	return &pb.RelayResult{Result: &pb.RelayResult_Response{Response: body}}, nil
}
