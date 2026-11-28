# Video

<a href="README.md">English</a> · 简体中文

Kite 插件：视频链接单独占一行，构建后变成播放器。

```markdown
https://cdn.example.com/2026/demo.mp4
```

变成带控制条的 `<video>`；

```markdown
https://www.bilibili.com/video/BV1xx411c7mD
https://youtu.be/dQw4w9WgXcQ
```

变成那两家自己的播放器。站点自己的文件同理，按附件面板复制的样子粘贴就行：

```markdown
[clip.mp4](clip.mp4)
[clip.mp4](/videos/clip.mp4)
```

除此之外什么都不改：句子里的链接还是链接，代码块里的地址原样保留。

## 认哪些地址

| 地址 | 变成 |
|---|---|
| `…/demo.mp4`、`…/demo.webm`、`…/demo.ogg` | 一个 `<video>` |
| `clip.mp4`、`clips/demo.webm` | 一个 `<video>`，指向页面旁边的文件 |
| `/videos/demo.mp4` | 一个 `<video>`，指向站点根目录下的文件 |
| `bilibili.com/video/BV…`、`b23.tv/…` | 哔哩哔哩的播放器，`loading="lazy"` |
| `youtube.com/watch?v=…`、`youtu.be/…` | YouTube 的播放器，走 `youtube-nocookie.com`，`loading="lazy"` |

站内地址原样写进播放器，不做改写：浏览器按页面地址解析它，插件不去猜文件在哪。只有结尾像视频文件的地址才会被当成视频，所以页面上的普通相对链接不会被顺手改成播放器。

播放器会写明文件类型——`video/mp4`、`video/webm`、`video/ogg`，从地址结尾推出来。原因是放在 CDN 或对象存储后面的文件常常一律返回 `application/octet-stream`，浏览器不认这个类型就不播；类型写在页面上，`Content-Type` 说不清也照样播。

同样的地址写成图片，`![](https://…/demo.mp4)`，也同样处理：不然那是一个坏掉的图片。

两种形式都只在独占一个段落时才生效。

## 为什么做成插件，而不是 `video` 短代码

短代码要求站点或主题里有对应模板，缺模板的站点会在那一行直接构建失败。这个插件改的是构建完成后的 HTML，所以任何主题都能用，也不需要打开 `markdown.unsafeHTML`。

主题自带 `layouts/_shortcodes/video.html` 时，短代码仍然是更好的选择：它能带 `poster` 和 `caption`，而一个粘进去的地址没地方放这两个参数。两者可以并存。

## 构建

```bash
make          # plugin.wasm，用 GOOS=wasip1 GOARCH=wasm 构建
make test     # 在本机跑转换逻辑的测试
```

要求 Go 1.27.4 或更新，与 Kite 本身一致：模块用打过补丁的工具链构建，`//go:wasmexport` 需要 1.24 以上。

## 使用

在站点里：

```bash
mkdir -p plugins && cp -r ../kite-plugin-video plugins/video
```

然后在 `kite.yaml`：

```yaml
plugins:
  enabled: [video]
```

`kite plugin verify plugins/video` 会按构建时的样子检查一遍。

## 限制

裸文件名只够得着文章自己目录里的文件，附件面板正是把文件放在那儿：页面 bundle 会把文件发布在页面旁边。以单个 `.md` 保存的文章，以及为整站上传的文件，都放在 `static/uploads`、发布在 `/uploads/`，从 `/posts/…/` 出发的裸文件名够不到它们，这类要写成 `/uploads/<文件名>`。

插件不能上传文件，也不能提高 Kite 32 MB 的上传上限。仓库放不下的大视频放 CDN 或对象存储，把地址粘进文章——这正是这个插件的用途。
