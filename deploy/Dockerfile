# 直接使用 Alpine 作为基础镜像
FROM alpine:latest

# 安装依赖和 shadowsocks-rust
RUN apk --no-cache add ca-certificates tzdata wget && \
    ln -sf /usr/share/zoneinfo/Asia/Shanghai /etc/localtime && \
    wget -O /tmp/ss.tar.xz https://github.com/shadowsocks/shadowsocks-rust/releases/download/v1.18.2/shadowsocks-v1.18.2.x86_64-unknown-linux-musl.tar.xz && \
    cd /tmp && tar -xf ss.tar.xz && ls -la && \
    mv sslocal /usr/local/bin/ss-local && \
    chmod +x /usr/local/bin/ss-local && \
    rm -rf /tmp/* && \
    apk del wget

WORKDIR /opt/auto-proxy

# 复制预编译的二进制文件
COPY auto-proxy-linux /usr/local/bin/auto-proxy
RUN chmod +x /usr/local/bin/auto-proxy

# 复制 web 文件
COPY web ./web

# 暴露端口
EXPOSE 1020 1080

# 运行
CMD ["/usr/local/bin/auto-proxy", "daemon"]
