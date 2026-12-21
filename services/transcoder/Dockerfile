FROM golang:1.27-alpine AS build
WORKDIR /src
# Контекст сборки — корень монорепо: общий go.mod и pkg/ рядом с сервисом.
COPY go.mod go.sum ./
RUN go mod download
COPY pkg ./pkg
COPY services/transcoder ./services/transcoder
RUN CGO_ENABLED=0 go build -o /out/transcoder ./services/transcoder/cmd/transcoder

# ffmpeg с libfdk_aac — быстрый AAC-энкодер нарезки. В apk его нет: лицензия
# FDK несовместима со свободной сборкой, поэтому собираем из официальных
# исходников. Нужен только транскодеру: ffprobe (audio_security) и один общий
# прогон на трек (ffmpeg_worker) — декодирование исходника, измерение
# громкости и пиков, нарезка в HLS. Готовых образов на обе платформы
# (arm64 для разработки, amd64 для сервера) с libfdk_aac нет.
FROM alpine:3.21 AS ffmpeg
# Версия и контрольная сумма официального tarball меняются только парой.
ARG FFMPEG_VERSION=7.1
ARG FFMPEG_SHA256=40973d44970dbc83ef302b0609f2e74982be2d85916dd2ee7472d30678a7abe6
RUN apk add --no-cache build-base pkgconf nasm xz fdk-aac-dev lame-dev \
    && wget -q "https://ffmpeg.org/releases/ffmpeg-${FFMPEG_VERSION}.tar.xz" -O /tmp/ffmpeg.tar.xz \
    && echo "${FFMPEG_SHA256}  /tmp/ffmpeg.tar.xz" | sha256sum -c - \
    && mkdir -p /opt/src \
    && tar -xf /tmp/ffmpeg.tar.xz -C /opt/src --strip-components=1 \
    && cd /opt/src \
    # libmp3lame сервису не нужен: на нём scripts/stress генерирует тестовые
    # mp3 ffmpeg'ом из этого образа.
    # Свои библиотеки — статически в бинарник, из системных остаются только
    # libfdk-aac и libmp3lame. Внешние библиотеки не подхватываем: сборка не
    # зависит от того, что случайно оказалось в этом слое.
    && ./configure \
        --prefix=/opt/ffmpeg \
        --disable-debug --disable-doc --disable-ffplay \
        --disable-autodetect --enable-nonfree --enable-libfdk-aac --enable-libmp3lame \
        --disable-shared --enable-static \
    && make -j"$(nproc)" \
    && make install

FROM alpine:3.21
# ffmpeg нужен сервису: ffprobe (audio_security) и нарезка в HLS (audio_cutter).
# Его внешние библиотеки приходят из стадии сборки, а не из apk: так они
# всегда той версии, против которой ffmpeg собран.
COPY --from=ffmpeg /opt/ffmpeg/bin/ffmpeg /opt/ffmpeg/bin/ffprobe /usr/local/bin/
COPY --from=ffmpeg /usr/lib/libfdk-aac.so* /usr/lib/libmp3lame.so* /usr/lib/
RUN apk add --no-cache ca-certificates && adduser -D app
USER app
WORKDIR /app
COPY --from=build /out/transcoder .
ENTRYPOINT ["./transcoder"]
