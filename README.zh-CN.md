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
make zip      # release 要附的那个包，由 kite 打包
make tar      # 随包发布的那些文件，打成 dist/<id>-<版本>.tar.gz
```

`make zip` 需要一个 `kite` 二进制；从 Kite 的源码目录里用：`make zip KITE=../kite/bin/kite`。

推送一个与 `plugin.yaml` 版本一致的 tag `v<版本>`，就会由 `.github/workflows/release.yml` 把这个 zip 发成 release。

应用中心收录的就是这个 zip；`make tar` 是同一批文件的 tarball，给更想要 tarball 的地方用。两者都可重现：同样的文件打出同样的字节，校验和才对得上。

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

## 从应用中心安装

被 [kite-plus/apps](https://github.com/kite-plus/apps) 收录之后，站点按名字装：

```bash
kite plugin add video
```

或者在后台的「系统 → 应用中心」里装，装之前会列出图标、许可和这个插件往页面里加什么。

索引指向的是本仓库自己的 release：tag 写成 `v<版本>`，附上 `<id>-<版本>.zip`，也就是 `kite plugin pack` 的产物。包里只有 `plugin.yaml`、`plugin.wasm`、`assets/`、`i18n/`、`LICENSE` 和两份 README，没有别的。

## 限制

裸文件名只够得着文章自己目录里的文件，附件面板正是把文件放在那儿：页面 bundle 会把文件发布在页面旁边。以单个 `.md` 保存的文章，以及为整站上传的文件，都放在 `static/uploads`、发布在 `/uploads/`，从 `/posts/…/` 出发的裸文件名够不到它们，这类要写成 `/uploads/<文件名>`。

插件不能上传文件，也不能提高 Kite 32 MB 的上传上限。仓库放不下的大视频放 CDN 或对象存储，把地址粘进文章——这正是这个插件的用途。

`kite plugin verify` 对这个插件报的是 `loads: []`，这个数字说的是它注入的代码：只有它自己的一张样式表。但它在页面里写出的播放器不算注入，也不是「什么都不连」——Bilibili 与 YouTube 的地址会变成 iframe，读者的浏览器会去这两家取内容。完全不允许连外网的站点，站内文件用 `video` 短代码放，这两个站点的地址就留成普通链接。
