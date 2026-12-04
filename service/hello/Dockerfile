# RPC 打包和部署暂时停用。
# FROM alpine:3.23 AS runtime-files

# RUN apk add --no-cache ca-certificates tzdata

# FROM scratch

# COPY --from=runtime-files /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
# COPY --from=runtime-files /usr/share/zoneinfo/Asia/Shanghai /usr/share/zoneinfo/Asia/Shanghai
# ENV TZ=Asia/Shanghai

# WORKDIR /app
# COPY hello /app/hello
# COPY etc /app/etc

# CMD ["./hello", "-f", "etc/hello.yaml"]
