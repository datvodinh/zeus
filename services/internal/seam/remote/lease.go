package remote

import pb "example.com/app/services/gen/protocolv1"

// leaseParts is a run's lease as the seam carries it: the plain values by variable, and the connections bound to
// hosts. Every value in it is a stand-in until the broker fills it in on the way to the run's computer.
type leaseParts struct {
	Env        map[string]string     `json:"env"`
	Connectors []*pb.LeasedConnector `json:"connectors"`
}
