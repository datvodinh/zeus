package broker

import (
	"context"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/broker/chat"
)

const postLimit = chat.PostLimit

func marksLine(ev *pb.StreamEvent) string { return chat.MarksLine(ev) }

func (s *Server) replyRef(ctx context.Context, stream, id string) (*pb.ReplyRef, *pb.StreamEvent, error) {
	return s.messages.ReplyRef(ctx, stream, id)
}
