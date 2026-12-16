CONTAINER_IMAGE ?= localhost/cairn-os:test
BUILDER_IMAGE ?= ghcr.io/osbuild/image-builder-cli:latest
OUTPUT_DIR := os/output
QCOW2 ?= $(OUTPUT_DIR)/bootc-fedora-45-qcow2-x86_64.qcow2
BLUEPRINT ?= config/examples/qemu-ignition.toml
BUTANE_IMAGE ?= quay.io/coreos/butane:release
IGNITION_SOURCE ?= config/examples/hostname.bu
IGNITION_CONFIG ?= config/examples/hostname.ign

.PHONY: container-build disk-build vm-run clean

container-build:
	podman build -f os/Containerfile -t $(CONTAINER_IMAGE) os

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
		$(if $(BLUEPRINT),-v "$(CURDIR)/$(BLUEPRINT):/blueprint.toml:ro") \
		$(BUILDER_IMAGE) \
		build \
		--output-dir /output \
		$(if $(BLUEPRINT),--blueprint /blueprint.toml) \
		--bootc-ref $(CONTAINER_IMAGE) \
		--bootc-default-fs ext4 \
		qcow2
	sudo chown -R "$$(id -u):$$(id -g)" $(OUTPUT_DIR)
	sudo podman rmi $(CONTAINER_IMAGE)

$(IGNITION_CONFIG): $(IGNITION_SOURCE)
	podman run --rm -i $(BUTANE_IMAGE) --strict --pretty < $< > $@

vm-run: $(QCOW2) $(IGNITION_CONFIG)
	qemu-system-x86_64 \
		-accel kvm \
		-cpu host \
		-smp 2 \
		-m 4096 \
		-bios /usr/share/OVMF/OVMF_CODE.fd \
		-fw_cfg "name=opt/com.coreos/config,file=$(CURDIR)/$(IGNITION_CONFIG)" \
		-snapshot \
		$(QCOW2)

clean:
	rm -rf $(OUTPUT_DIR)
	sudo podman rmi $(CONTAINER_IMAGE) || true
