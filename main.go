package main

import (
	"log"
	"net"
	"net/http"
	"os"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/playground"
	"github.com/usebruno/bruno-doggy-daycare/internal/attendance"
	"github.com/usebruno/bruno-doggy-daycare/internal/dogs"
	"github.com/usebruno/bruno-doggy-daycare/internal/feed"
	pb "github.com/usebruno/bruno-doggy-daycare/internal/feed/proto"
	"github.com/usebruno/bruno-doggy-daycare/internal/platform/db"
	"github.com/usebruno/bruno-doggy-daycare/internal/platform/server"
	"github.com/usebruno/bruno-doggy-daycare/internal/social"
	"github.com/usebruno/bruno-doggy-daycare/internal/social/graph"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

func main() {
	// 1. Setup DB
	dbPath := os.Getenv("DB_PATH")
	database, err := db.New(dbPath)
	if err != nil {
		log.Fatalf("failed to connect to db: %v", err)
	}
	defer database.Close()

	if err := db.RunMigrations(database); err != nil {
		log.Fatalf("failed to run migrations: %v", err)
	}

	// 2. Setup Repositories(Abstractions)
	dogsRepo := dogs.NewRepository(database)
	attendanceRepo := attendance.NewRepository(database)
	socialRepo := social.NewRepository(database)
	feedRepo := feed.NewRepository(database)

	// 3. Setup Hubs(Middlewares)
	attendanceHub := attendance.NewHub()
	go attendanceHub.Run()
	feedHub := feed.NewHub()
	go feedHub.Run()

	// 4. Setup Handlers(Controllers)
	dogsHandler := dogs.NewHandler(dogsRepo)
	attendanceHandler := attendance.NewHandler(attendanceRepo, attendanceHub)
	socialHandler := social.NewHandler(socialRepo)
	feedHandler := feed.NewHandler(feedRepo, feedHub)
	feedGRPC := feed.NewGRPCServer(feedRepo)

	// 5. Setup Router
	r := server.NewRouter()

	// Dogs
	r.Post("/dogs", dogsHandler.CreateDog)
	r.Get("/dogs", dogsHandler.ListDogs)
	r.Get("/dogs/{id}", dogsHandler.GetDog)
	r.Patch("/dogs/{id}", dogsHandler.UpdateDog)
	r.Delete("/dogs/{id}", dogsHandler.DeleteDog)

	// Attendance
	r.Mount("/", attendanceHandler.Routes())

	// Social
	r.Post("/dogs/{id}/friends/{friendId}", socialHandler.AddFriend)
	r.Delete("/dogs/{id}/friends/{friendId}", socialHandler.RemoveFriend)
	r.Delete("/dogs/{id}/friends/{friendId}", socialHandler.RemoveFriend)
	r.Get("/dogs/{id}/friends", socialHandler.ListFriends)

	// GraphQL
	srv := handler.NewDefaultServer(graph.NewExecutableSchema(graph.Config{Resolvers: &graph.Resolver{Repo: socialRepo}}))
	r.Handle("/graphql", srv)
	r.Handle("/playground", playground.Handler("GraphQL playground", "/graphql"))

	// Feed
	r.Post("/dogs/{id}/posts", feedHandler.CreatePost)
	r.Get("/dogs/{id}/feed", feedHandler.GetFeed)
	r.Get("/ws/feed", feedHub.HandleWebSocket)

	// 6. Start gRPC Server
	go func() {
		grpcPort := os.Getenv("GRPC_PORT")
		if grpcPort == "" {
			grpcPort = "50051"
		}
		lis, err := net.Listen("tcp", ":"+grpcPort)
		if err != nil {
			log.Fatalf("failed to listen: %v", err)
		}

		s := grpc.NewServer()
		pb.RegisterFeedServiceServer(s, feedGRPC)
		reflection.Register(s)
		log.Printf("Starting gRPC server on :%s", grpcPort)
		if err := s.Serve(lis); err != nil {
			log.Fatalf("failed to serve: %v", err)
		}
	}()

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Printf("Starting server on :%s", port)

	if err := http.ListenAndServe(":"+port, r); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
