.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara287-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara287 demo

grafico:
	./bin/ara287 grafico assets/grafico.svg

serve:
	./bin/ara287 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara287 demo > /dev/null
	./bin/ara287 auditar exemplo/grupo.json > /dev/null
	./bin/ara287 grafico /tmp/grafico-287.svg
	diff assets/grafico.svg /tmp/grafico-287.svg

clean:
	rm -f bin/.ara287-bin
