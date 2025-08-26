# ---------- build stage: Oracle Linux 8 (glibc 2.28) ----------
FROM oraclelinux:8-slim AS build
WORKDIR /src

RUN microdnf -y install gcc make glibc-devel git ca-certificates tar gzip && microdnf clean all

ENV GOVER=1.24.6
RUN curl -fsSL https://go.dev/dl/go${GOVER}.linux-amd64.tar.gz -o /tmp/go.tgz \
 && tar -C /usr/local -xzf /tmp/go.tgz
ENV PATH=/usr/local/go/bin:$PATH


COPY go.mod go.sum ./
RUN go mod download

COPY . .
ENV CGO_ENABLED=1
RUN go build -o /app/server ./cmd/server

# ---------- runtime stage: Oracle Linux 8 + Instant Client ----------
FROM oraclelinux:8-slim
WORKDIR /app


RUN microdnf -y install oracle-instantclient-release-el8 \
 && microdnf -y install oracle-instantclient-basiclite wget ca-certificates tzdata \
 && microdnf clean all

ENV TZ=Asia/Tashkent
COPY --from=build /app/server /app/server
EXPOSE 8080
ENTRYPOINT ["/app/server"]
