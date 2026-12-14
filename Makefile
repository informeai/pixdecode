.PHONY: build test run clean

build:
	go build -o pixdecode ./cmd/pixdecode

test:
	go test ./...

run: build
	./pixdecode "00020101021126680014br.gov.bcb.pix0127contato.informeai@gmail.com0215teste pixdecode520400005303986540510.505802BR5918WELLINGTON GADELHA6007MOSSORO62110507TX123456304BC35"

clean:
	rm -f pixdecode
