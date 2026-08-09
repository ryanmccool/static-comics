FROM alpine:latest

ENV STATIC_COMICS_DOWNLOADER_PATH=/downloads
ENV STATIC_COMICS_USER=abc
ENV STATIC_COMICS_UID=1000
ENV STATIC_COMICS_GID=1000

WORKDIR "/config"
RUN mkdir -p "${STATIC_COMICS_DOWNLOADER_PATH}" && addgroup -g "${STATIC_COMICS_GID}" "${STATIC_COMICS_USER}" && adduser \
    --disabled-password \
    --gecos "" \
    --home "$(pwd)" \
    --ingroup "${STATIC_COMICS_USER}" \
    --no-create-home \
    --uid "${STATIC_COMICS_UID}" \
    "${STATIC_COMICS_USER}" && \
    chown abc:abc /config "${STATIC_COMICS_DOWNLOADER_PATH}"

COPY static-comics /usr/local/bin/static-comics
RUN chmod +x /usr/local/bin/static-comics
USER "${STATIC_COMICS_USER}"
ENTRYPOINT ["/usr/local/bin/static-comics"]
