# syntax=docker/dockerfile:1
FROM python:3.13-slim-bookworm AS exporter
ENV GODOT_SILENCE_ROOT_WARNING=1
COPY web_export/install_editor.py /tmp/install_editor.py
RUN python /tmp/install_editor.py && godot --headless --version
RUN apt-get update && apt-get install -y --no-install-recommends fontconfig fonts-dejavu-core
WORKDIR /source
COPY . .
RUN mkdir /public && godot --headless --path /source --import \
    && godot --headless --path /source --export-release Web /public/index.html \
    && test -s /public/index.pck && test -s /public/index.wasm

RUN gzip -k -6 /public/index.wasm /public/index.js

FROM caddy:2-alpine
COPY --from=exporter /public/ /srv/legenz/
COPY web_export/godot-license.txt web_export/godot-notices.txt ui/fonts/dejavu-license.txt /srv/legenz/
