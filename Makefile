.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara980-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara980 demo

grafico:
	./bin/ara980 grafico assets/grafico.svg

serve:
	./bin/ara980 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara980 grafico /tmp/ara980-grafico-check.svg
	diff assets/grafico.svg /tmp/ara980-grafico-check.svg
	./bin/ara980 demo > /dev/null
	./bin/ara980 simular exemplo/planta.json > /dev/null

clean:
	rm -f bin/.ara980-bin
