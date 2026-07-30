.PHONY: build test exp1 exp2 exp3 exp4

build:
	go build -o biblioteca ./cmd/biblioteca

test:
	go test -v ./...
	go test -race -v ./...

# Experimento 1: Sequencial
exp1: build
	./biblioteca --mode sequential --readers 1 --writers 1 --ops 10000 --tui=false

# Experimento 2: Concorrente (Threads)
exp2: build
	./biblioteca --mode concurrent --readers 5 --writers 3 --ops 10000 --tui=false

# Experimento 3: Docker
exp3:
	docker compose up --build

# Experimento 4: Carga Máxima (10k, 100k, 1M)
exp4: build
	@echo "--- Carga: 10k operações ---"
	./biblioteca --mode concurrent --readers 5 --writers 3 --ops 1250 --tui=false
	@echo "\n--- Carga: 100k operações ---"
	./biblioteca --mode concurrent --readers 5 --writers 3 --ops 12500 --tui=false
	@echo "\n--- Carga: 1M operações ---"
	./biblioteca --mode concurrent --readers 5 --writers 3 --ops 125000 --tui=false

clean:
	rm -f biblioteca
	rm -rf results/*
