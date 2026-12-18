.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1720-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1720 demo
grafico:
	./bin/ara1720 grafico assets/grafico.svg
serve:
	./bin/ara1720 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1720 grafico /tmp/ara1720-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1720-grafico-check.svg
	./bin/ara1720 demo > /dev/null
	./bin/ara1720 score exemplo/score.json > /dev/null
clean:
	rm -f bin/.ara1720-bin
