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

echo "Creating Post..."
curl -s -X POST http://localhost:8080/dogs/$ID/posts -d '{"content":"Bruno arrived!","type":"ACTIVITY"}' | jq .

echo "Getting Feed..."
curl -s http://localhost:8080/dogs/$ID/feed | jq .

echo "Checking Out..."
curl -s -X POST http://localhost:8080/dogs/$ID/checkout -d '{"notes":"Afternoon shift"}' -H "Authorization: Bearer $TOKEN" | jq .

echo "Cleaning up..."
kill $PID
echo "Done."
exit 0