ARG BUILD_FROM

# 1. Build go2rtc from the pinned fix commit
FROM golang:1.27-alpine AS build
RUN apk add --no-cache git
WORKDIR /src
RUN git init -q . \
    && git remote add origin https://github.com/YossiKon/go2rtc \
    && git fetch -q --depth 1 origin 604df49130a7937871c65a54a80f2e5d577edd6b \
    && git checkout -q FETCH_HEAD
RUN CGO_ENABLED=0 go build -ldflags "-s -w" -trimpath -o /go2rtc .

# 2. Same runtime image as the official app, only the binary is replaced
FROM alexxit/go2rtc:1.11.0
COPY --from=build /go2rtc /usr/local/bin/go2rtc

# 3. Control channel over stdin: keep a stream open for a limited time
COPY run.sh /run.sh
RUN chmod +x /run.sh
CMD ["/run.sh"]
