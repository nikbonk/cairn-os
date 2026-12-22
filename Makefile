CONTAINER_IMAGE ?= localhost/cairn-os:test
BUILDER_IMAGE ?= ghcr.io/osbuild/image-builder-cli:latest
OUTPUT_DIR := os/output
QCOW2 ?= $(OUTPUT_DIR)/bootc-fedora-45-qcow2-x86_64.qcow2
PROTOC_FILE ?=

.PHONY: container-build disk-build vm-run clean proto-gen

container-build:
	podman build -f os/Containerfile -t $(CONTAINER_IMAGE) .

disk-build: container-build
	podman save $(CONTAINER_IMAGE) | sudo podman load
	mkdir -p $(OUTPUT_DIR)
	sudo podman run \
		--rm -it \
		--privileged \
		--pull=newer \
		--security-opt label=type:unconfined_t \
		-v "$(CURDIR)/$(OUTPUT_DIR):/output" \
		-v /var/lib/containers/storage:/var/lib/containers/storage \
		$(BUILDER_IMAGE) \
		build \
		--output-dir /output \
		--bootc-ref $(CONTAINER_IMAGE) \
		--bootc-default-fs ext4 \
		qcow2
	sudo chown -R "$$(id -u):$$(id -g)" $(OUTPUT_DIR)
	sudo podman rmi $(CONTAINER_IMAGE)

vm-run: $(QCOW2)
	qemu-system-x86_64 \
		-accel kvm \
		-cpu host \
		-smp 2 \
		-m 4096 \
		-bios /usr/share/OVMF/OVMF_CODE.fd \
		-snapshot \
		-nic user,model=virtio-net-pci,hostfwd=tcp:127.0.0.1:50051-:50051 \
		$(QCOW2)

clean:
	rm -rf $(OUTPUT_DIR)
	sudo podman rmi $(CONTAINER_IMAGE) || true

proto-gen:
	mkdir -p gen/go
	protoc \
		-I api/proto \
		--go_out="gen/go" \
		--go_opt="paths=source_relative" \
		--go-grpc_out="gen/go" \
		--go-grpc_opt="paths=source_relative" \
		$(PROTOC_FILE)
