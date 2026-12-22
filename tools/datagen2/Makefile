all:

.PHONY: grpc
grpc: protos/datagen.proto
	protoc --go_out=. --go-grpc_out=. $<

