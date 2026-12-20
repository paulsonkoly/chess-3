grpc: protos/tuner.proto
	protoc --go_out=. --go-grpc_out=. $<

# The traced eval package is generated from the engine eval sources by
# evalgen. It is not committed, regenerate it before building or testing.
.PHONY: traceeval test

traceeval:
	cd ../evalgen && go run . -inputDir ../../eval -outputDir ../tuner/eval

files=$(shell find . -name '*.go' -not -path './eval/*')

tuner: traceeval $(files)
	go build -tags tuner -o $@ $@.go

test: traceeval
	go test -tags tuner ./...
