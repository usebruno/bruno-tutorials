#!/bin/bash
set -e

# Start server in background
./api_server &
PID=$!
sleep 2

TOKEN="my-secret-token"

echo "Creating Dog..."
DOG=$(curl -s -X POST http://localhost:8080/dogs -d '{"name":"Bruno","breed":"Golden Retriever","owner_id":"user1","birthdate":"2020-01-01","notes":"Good boy"}')
echo $DOG
ID=$(echo $DOG | jq -r .id)

echo "Getting Dog..."
curl -s http://localhost:8080/dogs/$ID | jq .

echo "Checking In..."
curl -s -X POST http://localhost:8080/dogs/$ID/checkin -d '{"notes":"Morning shift"}' -H "Authorization: Bearer $TOKEN" | jq .

echo "Listing Stays..."
curl -s http://localhost:8080/dogs/$ID/stays | jq .

# Ensure grpcurl is available
if command -v grpcurl &> /dev/null; then
    echo "Creating Post (gRPC)..."
    grpcurl -plaintext -d "{\"dog_id\": \"$ID\", \"content\": \"Bruno arrived!\", \"type\": \"ACTIVITY\"}" localhost:50051 feed.FeedService/CreatePost
    
    echo "Getting Feed (gRPC)..."
    grpcurl -plaintext -d "{\"dog_id\": \"$ID\"}" localhost:50051 feed.FeedService/GetFeed
fi

echo "Adding Friend (GraphQL)..."
FRIEND_DOG=$(curl -s -X POST http://localhost:8080/dogs -d '{"name":"FriendDog","breed":"Poodle","owner_id":"user2","birthdate":"2021-01-01","notes":"Friendly"}')
FRIEND_ID=$(echo $FRIEND_DOG | jq -r .id)

curl -s -X POST http://localhost:8080/graphql \
  -H "Content-Type: application/json" \
  -d "{\"query\": \"mutation { addFriend(dogID: \\\"$ID\\\", friendID: \\\"$FRIEND_ID\\\") { dog_id_1 dog_id_2 } }\"}" | jq .

echo "Listing Friends (GraphQL)..."
curl -s -X POST http://localhost:8080/graphql \
  -H "Content-Type: application/json" \
  -d "{\"query\": \"query { friends(dogID: \\\"$ID\\\") }\"}" | jq .

echo "Checking Out..."
curl -s -X POST http://localhost:8080/dogs/$ID/checkout -d '{"notes":"Afternoon shift"}' -H "Authorization: Bearer $TOKEN" | jq .

echo "Cleaning up..."
kill $PID
echo "Done."
exit 0