# Run Reims-Go on Arch Linux

This guide is for any Arch Linux x86_64 machine, including Arch derivatives that use the same official package names. Linux ARM64 is not a supported host.

The Linux client is built from this repository. There is no published Linux desktop package yet. A portable Linux runtime is also unpublished, so `runtime fetch` currently stops with `Linux runtime not published`. Install a trusted local `linux-x86_64` runtime archive before starting a VM. The system QEMU package is not a substitute.

One Arch x86_64 KVM host has built the client, started an Intel macOS guest, and used NAT. Other CPUs, GPUs, and Arch installs remain 待验证.

## What the machine needs

- Arch Linux x86_64
- CPU virtualization enabled in firmware (Intel VT-x or AMD SVM)
- `/dev/kvm` present and readable by your user
- A Vulkan driver for the GPU that will accelerate the guest
- Enough free space for the data folder, runtime, installer, and virtual disk. Put that folder on a disk the current user can write.

## Install packages

Build tools and the desktop client:

```sh
sudo pacman -S --needed base-devel gcc pkgconf go nodejs pnpm gtk3 webkit2gtk-4.1 libsecret
```

The Linux build uses Go, pnpm, and WebKitGTK directly. It does not need the Wails CLI. Use Go 1.26 or newer, Node.js 22 or newer, and pnpm 10 or newer.

Libraries the portable QEMU runtime loads from the host:

```sh
sudo pacman -S --needed gtk3 glib2 libepoxy pixman libpng gnutls libusb libseccomp alsa-lib libpulse libpipewire libjpeg-turbo opus vulkan-icd-loader mesa libdrm zstd systemd-libs
```

`spice`, `libslirp`, and `dtc` ship inside the portable runtime. Do not install the distribution QEMU stack to replace that runtime.

Install the Vulkan driver that matches the GPU:

```sh
# Intel
sudo pacman -S --needed vulkan-intel
# AMD
sudo pacman -S --needed vulkan-radeon
# NVIDIA proprietary driver
sudo pacman -S --needed nvidia-utils
```

A desktop Secret Service, such as `gnome-keyring` or `kwallet`, stores plugin secrets when the session bus provides one. If Secret Service is missing, the client keeps a local fallback key in the user config directory and continues.

## Allow KVM

Confirm firmware virtualization and the device node:

```sh
lscpu | grep -i virtualization
ls -l /dev/kvm
```

If `/dev/kvm` is missing, load the vendor module and check again:

```sh
sudo modprobe kvm_intel   # Intel
sudo modprobe kvm_amd     # AMD
```

If the node exists but your user cannot open it:

```sh
sudo usermod -aG kvm "$USER"
```

Log out and back in, then run `id` and confirm `kvm` is listed. `doctor` reports permission denied until that new login.

## Build and start the client

From the repository root:

```sh
node scripts/build-linux.mjs
.debug/runs/linux-client/reims-go doctor
.debug/runs/linux-client/reims-go
```

The build writes the desktop binary `.debug/runs/linux-client/reims-go`. Start that binary directly. It expects WebKitGTK 4.1 helpers from `webkit2gtk-4.1`.

On first launch, choose a data folder owned by your user. The default suggestion is `~/reims-go-data`. The location pointer lives in `~/.config/reims-go` unless `XDG_CONFIG_HOME` is set.

Linux updates are manual. In-app self-update stays unavailable.

## Install a portable runtime

Online fetch does not currently offer a Linux runtime:

```sh
.debug/runs/linux-client/reims-go runtime fetch
```

Install a trusted local archive instead. Keep the matching `.sha256` sidecar beside the archive when you have one:

```sh
.debug/runs/linux-client/reims-go runtime install /absolute/path/to/reims-runtime-linux-x64-<commit>.tar.zst
.debug/runs/linux-client/reims-go runtime list
.debug/runs/linux-client/reims-go doctor
```

The archive name must be the Linux x86_64 portable bundle, and `manifest.json` must declare platform `linux-x86_64`. A Windows runtime archive will not activate on Linux. If the runtime is missing, the client stays usable for setup and refuses to start a VM.

## Create and start a VM

After the runtime is active:

1. Choose a data folder and confirm `doctor` reports KVM ready, a Vulkan GPU, and an installed runtime.
2. Create a VM from an offline Intel macOS installer.
3. Start the VM. Guest start on hardware other than the one tested Arch host remains 待验证.
4. Enable NAT in the VM network settings while the VM is stopped, then start it again.

Linux guest networking is QEMU user-mode NAT. macOS sees that adapter as Ethernet. There is no virtual Wi-Fi device, so Setup Assistant and System Settings should use the Ethernet service. Per-VM physical uplinks stay Windows-only.

## Check the host

```sh
.debug/runs/linux-client/reims-go doctor
.debug/runs/linux-client/reims-go version
```

`doctor` distinguishes a missing `/dev/kvm`, permission denied, disabled CPU virtualization, and a ready KVM host. It also reports Vulkan ICDs and whether a portable runtime is installed.

## Limits on Arch Linux

- Host support is x86_64 only.
- The desktop uses a native title bar. Tray support is not available yet.
- CPU affinity, performance-core pinning, raw disks, and Defender controls stay closed.
- Physical NIC bridging stays Windows-only.
- GPU acceleration on GPUs other than the tested host remains 待验证.
- A full unattended auto-install run remains 待验证. Guest typing currently assumes a US keyboard layout.
