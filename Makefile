.PHONY: web build test clean

# Remove only generated artefacts so internal/api/static/.gitkeep survives.
web:
	rm -rf internal/api/static/assets internal/api/static/index.html
	cd web && npm install && npm run build

build: web
	go build ./...

test:
	go test ./...
	cd web && npm run test

clean:
	rm -rf internal/api/static/assets internal/api/static/index.html web/node_modules
