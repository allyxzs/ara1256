.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1256-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1256 demo
grafico:
	./bin/ara1256 grafico assets/grafico.svg
serve:
	./bin/ara1256 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1256 grafico /tmp/ara1256-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1256-grafico-check.svg
	./bin/ara1256 demo > /dev/null
	./bin/ara1256 diagnose exemplo/metricas.json > /dev/null
clean:
	rm -f bin/.ara1256-bin
