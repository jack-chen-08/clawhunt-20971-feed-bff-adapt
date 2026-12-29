# Dockerfile · pid 20971 复跑镜像（Go BFF 跨端适配题包）
# Go + python3 双栈（服务与 verifier 只用标准库、go.mod 零 require、全离线），
# 基镜像取 golang:1.22-bookworm（与 go.mod 的 go 1.22 对齐），再装 python3 跑 verifier 驱动 go test。
FROM golang:1.22-bookworm

ENV REPORT_DIR=/srv/out
ENV GOCACHE=/tmp/gocache
ENV GOTOOLCHAIN=local

WORKDIR /srv

RUN apt-get update && apt-get install -y --no-install-recommends python3 ca-certificates \
    && rm -rf /var/lib/apt/lists/*

COPY . .

RUN mkdir -p /srv/out /tmp/gocache \
    && chmod 777 /srv/out /tmp/gocache \
    && chmod -R a+rX /srv \
    && useradd -m -u 10001 runner

USER 10001

# 默认跑参考解（03_reference，应 59/59 全绿；写原始输出到 /srv/out）
CMD ["python3", "04_verifier/run_verifier.py", "03_reference"]
