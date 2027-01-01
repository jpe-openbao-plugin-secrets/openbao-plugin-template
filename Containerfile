# The image holds the released Linux program only. OpenBao reads ENTRYPOINT to find the plugin in it.
FROM scratch
ARG TARGETPLATFORM
COPY $TARGETPLATFORM/openbao-plugin-secrets-example /openbao-plugin-secrets-example
ENTRYPOINT ["/openbao-plugin-secrets-example"]
