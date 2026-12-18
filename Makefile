.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1708-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1708 demo
grafico:
	./bin/ara1708 grafico assets/grafico.svg
serve:
	./bin/ara1708 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1708 grafico /tmp/ara1708-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1708-grafico-check.svg
	./bin/ara1708 demo > /dev/null
	./bin/ara1708 analyze exemplo/medidas.json > /dev/null
clean:
	rm -f bin/.ara1708-bin
