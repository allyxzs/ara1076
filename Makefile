.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1076-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1076 demo
grafico:
	./bin/ara1076 grafico assets/grafico.svg
serve:
	./bin/ara1076 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1076 grafico /tmp/ara1076-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1076-grafico-check.svg
	./bin/ara1076 demo > /dev/null
	./bin/ara1076 guide exemplo/guia.json > /dev/null
clean:
	rm -f bin/.ara1076-bin
