package main

import (
	"log"
	"net/http"
	"os"

	"github.com/usebruno/bruno-doggy-daycare/internal/attendance"
	"github.com/usebruno/bruno-doggy-daycare/internal/dogs"
	"github.com/usebruno/bruno-doggy-daycare/internal/feed"
	"github.com/usebruno/bruno-doggy-daycare/internal/platform/db"
	"github.com/usebruno/bruno-doggy-daycare/internal/platform/server"
	"github.com/usebruno/bruno-doggy-daycare/internal/social"
)

func main() {
	// 1. Setup DB
	dsn := os.Getenv("DB_DSN")
	database, err := db.New(dsn)
	if err != nil {
		log.Fatalf("failed to connect to db: %v", err)
	}
	defer database.Close()

	if err := db.RunMigrations(database); err != nil {
		log.Fatalf("failed to run migrations: %v", err)
	}

	// 2. Setup Repositories
	dogsRepo := dogs.NewRepository(database)
	attendanceRepo := attendance.NewRepository(database)
	socialRepo := social.NewRepository(database)
	feedRepo := feed.NewRepository(database)

	// 3. Setup Hubs
	attendanceHub := attendance.NewHub()
	go attendanceHub.Run()

	feedHub := feed.NewHub()
	go feedHub.Run()

	// 4. Setup Handlers
	dogsHandler := dogs.NewHandler(dogsRepo)
	attendanceHandler := attendance.NewHandler(attendanceRepo, attendanceHub)
	socialHandler := social.NewHandler(socialRepo)
	feedHandler := feed.NewHandler(feedRepo, feedHub)

	// 5. Setup Router
	r := server.NewRouter()

	// Dogs
	r.Post("/dogs", dogsHandler.CreateDog)
	r.Get("/dogs", dogsHandler.ListDogs)
	r.Get("/dogs/{id}", dogsHandler.GetDog)
	r.Patch("/dogs/{id}", dogsHandler.UpdateDog)
	r.Delete("/dogs/{id}", dogsHandler.DeleteDog)

	// Attendance
	r.Post("/dogs/{id}/checkin", attendanceHandler.CheckIn)
	r.Post("/stays/{stayId}/checkout", attendanceHandler.CheckOut)
	r.Post("/dogs/{id}/checkout", attendanceHandler.CheckOutByDog)
	r.Get("/dogs/{id}/stays", attendanceHandler.ListDogStays)
	r.Get("/stays/current", attendanceHandler.ListCurrentStays)
	r.Get("/ws/attendance", attendanceHub.HandleWebSocket)

	// Social
	r.Post("/dogs/{id}/friends/{friendId}", socialHandler.AddFriend)
	r.Delete("/dogs/{id}/friends/{friendId}", socialHandler.RemoveFriend)
	r.Get("/dogs/{id}/friends", socialHandler.ListFriends)

	// Feed
	r.Post("/dogs/{id}/posts", feedHandler.CreatePost)
	r.Get("/dogs/{id}/feed", feedHandler.GetFeed)
	r.Get("/ws/feed", feedHub.HandleWebSocket)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Printf("Starting server on :%s", port)
	http.ListenAndServe(":"+port, r)
}
