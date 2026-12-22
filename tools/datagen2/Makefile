EXE := datagen2

all: datagen

.PHONY: datagen
datagen:
	go build -o $(EXE) .

.PHONY: clean
clean:
	rm -f $(EXE)

.PHONY: grpc
grpc: protos/datagen.proto
	protoc --go_out=. --go-grpc_out=. $<
