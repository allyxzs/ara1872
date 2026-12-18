.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara1872-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara1872 demo

grafico:
	./bin/ara1872 grafico assets/grafico.svg

serve:
	./bin/ara1872 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara1872 grafico /tmp/ara1872-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1872-grafico-check.svg
	./bin/ara1872 demo > /dev/null
	./bin/ara1872 assess exemplo/entrada.json > /dev/null

clean:
	rm -f bin/.ara1872-bin
