.PHONY: go-dev svelte-dev

# Run Svelte dev server
go-dev:
	@echo "Starting Go server..."
	go run main.go

# Run Svelte dev server
svelte-dev:
	@echo "Starting Svelte dev server..."
	cd services/web/svelte && npm run dev
