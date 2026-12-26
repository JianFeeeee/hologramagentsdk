# 多平台构建

## 默认就是多平台

`hmapdev build` 默认 bundle 模式，一次产出含 **linux/amd64 + darwin/amd64** 的单个 `.hmap`：

```
dist/myplugin_bundle.hmap
  └── plugin.bin.linux.amd64
  └── plugin.bin.darwin.amd64
```

Windows 原生插件目标**不支持**（`homed` 已放弃 Windows 原生支持，改走 WSL2，即 linux/amd64）；
构造 Windows 目标会被 `hmapdev` 在构建前明确拒绝。

安装时内核挑当前平台那份，重命名为 `plugin.bin`。

## 逐平台构建

```bash
hmapdev build --no-bundle        # 按 plg.json 的 targets 构建
hmapdev build --target linux/arm64   # 追加一个目标
```

`plg.json` 里声明目标：

```json
{
  "name": "myplugin",
  "version": "1.0.0",
  "targets": "linux/amd64,linux/arm64"
}
```

单平台输出文件名：`{name}_{os}_{arch}.hmap`。

## 交叉编译

子进程插件**不再需要 cgo**，所以交叉编译不需要目标平台的 C 工具链 ——
这是 v1.0.0 的收益之一。

!!! note "bundle 模式忽略 `targets`"
    固定构建 linux/amd64、darwin/amd64。如果你只需要其中一个，用 `--no-bundle` 更快。

## 平台支持

- `homed` 仅支持 Linux 与 macOS；macOS 需在原生 macOS 构建（CGO + sqlite3）。
- Windows 用户通过 WSL2 运行 Linux 版内核；插件使用 `linux/amd64` 产物，不需要单独的平台分支。
- 插件与内核跨进程协议与平台无关；唯一要注意的是插件自己调用的外部命令/工具是否该平台可用。

## 下一步

- [打包与发布](packaging.md)
- [环境与工具链](getting-started.md)
