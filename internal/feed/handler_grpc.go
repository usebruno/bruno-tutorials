package feed

import (
	"context"

	"google.golang.org/protobuf/types/known/timestamppb"

	pb "github.com/usebruno/bruno-doggy-daycare/internal/feed/proto"
)

type GRPCServer struct {
	pb.UnimplementedFeedServiceServer
	repo Repository
}

func NewGRPCServer(repo Repository) *GRPCServer {
	return &GRPCServer{repo: repo}
}

func (s *GRPCServer) CreatePost(ctx context.Context, req *pb.CreatePostRequest) (*pb.Post, error) {
	params := CreatePostParams{
		DogID:    req.DogId,
		Content:  req.Content,
		MediaURL: req.MediaUrl,
		Type:     req.Type,
	}

	post, err := s.repo.Create(ctx, params)
	if err != nil {
		return nil, err
	}

	return &pb.Post{
		PostId:    post.PostID,
		DogId:     post.DogID,
		Content:   post.Content,
		MediaUrl:  post.MediaURL,
		Type:      post.Type,
		CreatedAt: timestamppb.New(post.CreatedAt),
	}, nil
}

func (s *GRPCServer) GetFeed(req *pb.GetFeedRequest, stream pb.FeedService_GetFeedServer) error {
	// Default limit/offset
	limit := int(req.Limit)
	if limit <= 0 {
		limit = 10
	}
	offset := int(req.Offset)

	// Using context from stream
	posts, err := s.repo.List(stream.Context(), req.DogId, limit, offset)
	if err != nil {
		return err
	}

	for _, p := range posts {
		if err := stream.Send(&pb.Post{
			PostId:    p.PostID,
			DogId:     p.DogID,
			Content:   p.Content,
			MediaUrl:  p.MediaURL,
			Type:      p.Type,
			CreatedAt: timestamppb.New(p.CreatedAt),
		}); err != nil {
			return err
		}
	}

	return nil
}
