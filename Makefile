run:
	go run cmd/api/main.go

loadtest-predict: 
	BASE_URL=http://localhost:8082 k6 run loadtest/predict.js

loadtest-update:
	BASE_URL=http://localhost:8082 k6 run loadtest/update.js
