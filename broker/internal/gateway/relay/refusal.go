package relay

import (
	"cmp"
	"fmt"
	"strconv"
	"strings"

	"example.com/app/shared/common"
	"example.com/app/shared/common/wire"
	"example.com/app/shared/computers"
	pb "example.com/app/shared/gen/protocolv1"
)

func named(d *computers.Machine) string { return cmp.Or(d.Name(), "the project's machine") }

// refusal is a computer's own refusal, whole. A daemon of another version may refuse what it does not know yet, in
// words that say nothing of that, so a request it calls bad also names both versions.
func refusal(d *computers.Machine, r *pb.RelayReply) error {
	e := &wire.Error{Code: r.ErrorCode, Message: r.ErrorMessage, Reason: r.ErrorReason, Counts: r.ErrorCounts}
	if e.Code == "bad_request" && behind(d.Version, common.Version) {
		e.Message = fmt.Sprintf("%s. %s runs daemon %s and this broker is %s: update the daemon and try again", strings.TrimSuffix(e.Message, "."), named(d), d.Version, common.Version)
	}
	return e
}

// behind says whether a daemon is a release older than the broker. A broker built from a checkout ("dev") counts as
// newer than every release.
func behind(daemon, broker string) bool {
	d, ok := release(daemon)
	if !ok {
		return false
	}
	b, ok := release(broker)
	if !ok {
		return true
	}
	for i := range d {
		if d[i] != b[i] {
			return d[i] < b[i]
		}
	}
	return false
}

func release(v string) (out [3]int, ok bool) {
	parts := strings.Split(strings.TrimPrefix(v, "v"), ".")
	if len(parts) != len(out) {
		return out, false
	}
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil {
			return out, false
		}
		out[i] = n
	}
	return out, true
}
