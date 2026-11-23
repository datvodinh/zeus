package stack

import (
	"reflect"

	pb "example.com/app/services/gen/protocolv1"
)

// setParams puts a oneof wrapper such as &pb.Request_ChatSend{...} into a request.
func setParams(req *pb.Request, p any) {
	reflect.ValueOf(req).Elem().FieldByName("Params").Set(reflect.ValueOf(p))
}
