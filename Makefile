.PHONY: go-dev svelte-dev

# Run Svelte dev server
go-dev:
	@echo "Starting Go server..."
	go run main.go

# Run React dev server
react-dev:
	@echo "Starting React dev server..."
	cd services/web/react && npm run dev
