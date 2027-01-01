# 酷壳 - CoolShell 电子存档

谨纪念和保存陈皓先生的公开的技术分享内容，感恩皓叔对中文互联网，尤其是技术领域无私的分享。

![](.github/farewell.png)

## 使用方法

可以直接运行可执行文件，也可以使用 Docker。启动后，在浏览器中打开 [http://localhost:8080](http://localhost:8080) 即可阅读。

### 直接运行

从 [GitHub Releases](https://github.com/soulteary/forever-coolshell/releases/latest) 下载适合你电脑的压缩包。macOS 选择 `darwin`，Linux 选择 `linux`。处理器架构为 x86-64 时选择 `amd64`，为 ARM64 时选择 `arm64`。进入解压后的目录，运行以下命令。

```bash
./coolshell
```

### 使用 Docker

[Docker Hub](https://hub.docker.com/r/soulteary/forever-coolshell/tags) 上的 `v1.0.1` 和 `latest` 均支持 `linux/amd64` 和 `linux/arm64`。Docker 会自动选择与当前平台匹配的镜像。

要固定使用 `v1.0.1`，运行以下命令。

```bash
docker run --rm -p 8080:8080 soulteary/forever-coolshell:v1.0.1
```

要在每次启动时拉取最新版本，使用 `latest` 标签并加上 `--pull=always`。

```bash
docker run --rm --pull=always -p 8080:8080 soulteary/forever-coolshell:latest
```

### 自定义端口

默认端口是 `8080`。如需通过 [http://localhost:10240](http://localhost:10240) 访问，可根据运行方式选择以下命令。

```bash
# 直接运行时，用 PORT 指定监听端口
PORT=10240 ./coolshell

# 使用 Docker 时，只需将宿主机的 10240 端口映射到容器的 8080 端口
docker run --rm -p 10240:8080 soulteary/forever-coolshell:v1.0.1
```

## 最后

[@haoel](https://github.com/haoel)，再也听不到你吐槽 WordPress 数据库挂掉、CDN 等维护问题了。

你的博客内容会一直留存下去的。

--EOF 晓白
