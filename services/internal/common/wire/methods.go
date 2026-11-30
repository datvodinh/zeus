package wire

import (
	"strings"

	"google.golang.org/protobuf/reflect/protoreflect"

	pb "example.com/app/services/gen/protocolv1"
)

// MethodName derives the dotted method name from the request's params case (chat_send -> chat.send).
func MethodName(req *pb.Request) string {
	m := req.ProtoReflect()
	od := m.Descriptor().Oneofs().ByName("params")
	fd := m.WhichOneof(od)
	if fd == nil {
		return ""
	}
	return dotted(fd.Name())
}

func dotted(n protoreflect.Name) string {
	return strings.Replace(string(n), "_", ".", 1)
}
