.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1912-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1912 demo
grafico:
	./bin/ara1912 grafico assets/grafico.svg
serve:
	./bin/ara1912 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1912 grafico /tmp/ara1912-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1912-grafico-check.svg
	./bin/ara1912 demo > /dev/null
	./bin/ara1912 beans exemplo/beans.json > /dev/null
clean:
	rm -f bin/.ara1912-bin
