.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara616-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara616 demo

grafico:
	./bin/ara616 grafico assets/grafico.svg

serve:
	./bin/ara616 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara616 grafico /tmp/ara616-grafico-check.svg
	diff assets/grafico.svg /tmp/ara616-grafico-check.svg
	./bin/ara616 demo > /dev/null

clean:
	rm -f bin/.ara616-bin
