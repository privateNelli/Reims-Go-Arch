# 在 Arch Linux 上运行 Reims-Go

本文适用于任意 Arch Linux x86_64 主机，也包括软件包名称与官方仓库一致的 Arch 衍生发行版。Linux ARM64 不是受支持的宿主。

Linux 客户端从本仓库构建，目前没有已发布的 Linux 桌面安装包。便携 Linux 运行时也尚未发布，因此 `runtime fetch` 会返回 `Linux runtime not published`。启动虚拟机前，先导入可信的本地 `linux-x86_64` 运行时归档。系统自带的 QEMU 不能顶替该运行时。

已有一台 Arch x86_64 KVM 主机完成客户端构建、Intel macOS 客体启动和 NAT。其他处理器、显卡和 Arch 安装仍待验证。

## 主机条件

- Arch Linux x86_64
- 固件中已开启处理器虚拟化（Intel VT-x 或 AMD SVM）
- 存在 `/dev/kvm`，且当前用户可以读取
- 用于加速客体的显卡已安装 Vulkan 驱动
- 数据目录所在磁盘有足够空间，并且当前用户可写

## 安装软件包

构建工具和桌面客户端：

```sh
sudo pacman -S --needed base-devel gcc pkgconf go nodejs pnpm gtk3 webkit2gtk-4.1 libsecret
```

Linux 构建直接使用 Go、pnpm 和 WebKitGTK，不需要 Wails CLI。Go 需 1.26 或更新，Node.js 需 22 或更新，pnpm 需 10 或更新。

便携 QEMU 运行时从宿主加载的库：

```sh
sudo pacman -S --needed gtk3 glib2 libepoxy pixman libpng gnutls libusb libseccomp alsa-lib libpulse libpipewire libjpeg-turbo opus vulkan-icd-loader mesa libdrm zstd systemd-libs
```

`spice`、`libslirp` 和 `dtc` 随便携运行时提供。不要用发行版 QEMU 替换该运行时。

按显卡安装 Vulkan 驱动：

```sh
# Intel
sudo pacman -S --needed vulkan-intel
# AMD
sudo pacman -S --needed vulkan-radeon
# NVIDIA 专有驱动
sudo pacman -S --needed nvidia-utils
```

桌面密钥环（如 `gnome-keyring` 或 `kwallet`）在会话总线提供 Secret Service 时保存插件机密。若没有 Secret Service，客户端会在用户配置目录保存本地回退密钥并继续运行。

## 允许 KVM

确认固件虚拟化和设备节点：

```sh
lscpu | grep -i virtualization
ls -l /dev/kvm
```

若缺少 `/dev/kvm`，加载对应模块后再检查：

```sh
sudo modprobe kvm_intel   # Intel
sudo modprobe kvm_amd     # AMD
```

若节点存在但当前用户无法打开：

```sh
sudo usermod -aG kvm "$USER"
```

注销并重新登录，再用 `id` 确认已包含 `kvm`。在重新登录之前，`doctor` 会报告权限不足。

## 构建并启动客户端

在仓库根目录：

```sh
node scripts/build-linux.mjs
.debug/runs/linux-client/reims-go doctor
.debug/runs/linux-client/reims-go
```

构建产物是 `.debug/runs/linux-client/reims-go`。该启动脚本会运行 `reims-go.bin`，并要求 `webkit2gtk-4.1` 提供 WebKitGTK 4.1 辅助进程。

首次启动时选择当前用户拥有的数据目录。默认建议是 `~/reims-go-data`。位置指针保存在 `~/.config/reims-go`；若设置了 `XDG_CONFIG_HOME`，则保存在该目录下。

Linux 更新需手动完成，应用内自更新保持不可用。

## 安装便携运行时

在线获取目前不提供 Linux 运行时：

```sh
.debug/runs/linux-client/reims-go runtime fetch
```

改为导入可信的本地归档。若有匹配的 `.sha256` 旁路文件，把它放在归档旁边：

```sh
.debug/runs/linux-client/reims-go runtime install /absolute/path/to/reims-runtime-linux-x64-<commit>.tar.zst
.debug/runs/linux-client/reims-go runtime list
.debug/runs/linux-client/reims-go doctor
```

归档须为 Linux x86_64 便携包，且 `manifest.json` 声明平台 `linux-x86_64`。Windows 运行时归档不会在 Linux 上激活。运行时缺失时，客户端仍可用于设置，并拒绝启动虚拟机。

## 创建并启动虚拟机

运行时激活后：

1. 选择数据目录，并确认 `doctor` 报告 KVM 就绪、存在 Vulkan GPU，且已安装运行时。
2. 用离线 Intel macOS 安装介质创建虚拟机。
3. 启动虚拟机。在已测 Arch 主机以外的硬件上启动客体仍待验证。
4. 在虚拟机停止时，于网络设置中启用 NAT，然后再启动。

Linux 客体网络使用 QEMU 用户态 NAT。macOS 会把该适配器识别为以太网。没有虚拟 Wi-Fi 设备，设置助理和系统设置应使用以太网服务。按虚拟机选择的物理出口仍仅支持 Windows。

## 检查宿主

```sh
.debug/runs/linux-client/reims-go doctor
.debug/runs/linux-client/reims-go version
```

`doctor` 会区分缺少 `/dev/kvm`、权限不足、处理器虚拟化关闭和 KVM 就绪，并报告 Vulkan ICD 以及是否已安装便携运行时。

## Arch Linux 上的限制

- 宿主仅支持 x86_64。
- 桌面使用原生标题栏，托盘暂不可用。
- 处理器亲和性、性能核心绑定、原始磁盘和 Defender 控制保持关闭。
- 物理网卡桥接仍仅支持 Windows。
- 已测主机以外的显卡加速仍待验证。
- 完整无人值守自动安装仍待验证。客体键入目前按美式键盘布局发送。
