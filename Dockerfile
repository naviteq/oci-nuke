# This image packages the binary goreleaser already built for the target
# platform; it does not compile Go. Digest pin is maintained by Renovate.
# checkov:skip=CKV_DOCKER_2: one-shot CLI container — there is no long-running process to health-check.
FROM cgr.dev/chainguard/wolfi-base:latest@sha256:cc7d4006ee760d035bbfb8475cabbed324d2ee400bfce8972742a318608d31fd

COPY oci-nuke /usr/local/bin/oci-nuke

# wolfi-base ships nonroot at 65532; oci-nuke needs no privileged access.
USER 65532:65532

ENTRYPOINT ["/usr/local/bin/oci-nuke"]
