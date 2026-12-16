.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara844-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara844 demo

grafico:
	./bin/ara844 grafico assets/grafico.svg

serve:
	./bin/ara844 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara844 grafico /tmp/ara844-grafico-check.svg
	diff assets/grafico.svg /tmp/ara844-grafico-check.svg
	./bin/ara844 demo > /dev/null

clean:
	rm -f bin/.ara844-bin
