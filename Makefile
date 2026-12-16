.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara136-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara136 demo

grafico:
	./bin/ara136 grafico assets/grafico.svg

serve:
	./bin/ara136 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara136 grafico /tmp/ara136-grafico-check.svg
	diff assets/grafico.svg /tmp/ara136-grafico-check.svg
	./bin/ara136 demo > /dev/null
	./bin/ara136 experimento exemplo/experimento-exemplo.json > /dev/null

clean:
	rm -f bin/.ara136-bin
