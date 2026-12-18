.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara2044-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara2044 demo
grafico:
	./bin/ara2044 grafico assets/grafico.svg
serve:
	./bin/ara2044 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara2044 grafico /tmp/ara2044-grafico-check.svg
	diff assets/grafico.svg /tmp/ara2044-grafico-check.svg
	./bin/ara2044 demo > /dev/null
	./bin/ara2044 gate exemplo/items.json > /dev/null
clean:
	rm -f bin/.ara2044-bin
