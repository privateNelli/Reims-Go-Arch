import type { host } from '../../wailsjs/go/models'

type Status = 'unsupported' | 'not_ready' | 'probing' | 'failed' | 'ready' | 'authorization_required'
export type UpdateMode = 'automatic' | 'manual' | 'unavailable'
type HostProvider = 'whpx' | 'apple_vz' | 'kvm' | 'none'
export type HostCapabilities = Omit<host.Capabilities, 'provider' | 'virtualization' | 'runner' | 'update' | 'credentials' | 'convertValues'> & {
  provider: HostProvider
  virtualization: Status
  runner: Status
  update: UpdateMode
  credentials: 'keychain' | 'dpapi' | 'secret_service' | 'unsupported'
  packet_uplink?: boolean
  portable_runtime?: boolean
}

export type HostPlatform = Pick<host.Report, 'os' | 'arch' | 'apple_virtualization'> & {
  capabilities?: Omit<HostCapabilities, 'portable_runtime' | 'packet_uplink'> & { portable_runtime?: boolean; packet_uplink?: boolean }
  whpx?: string
}

function linuxX64(host?: HostPlatform): boolean {
  if (host) return host.os === 'linux' && host.arch === 'amd64'
  return typeof navigator !== 'undefined' && /linux/i.test(navigator.platform) && !/android/i.test(navigator.userAgent)
}

function withPortableRuntime(caps: Omit<HostCapabilities, 'portable_runtime' | 'packet_uplink'> & { portable_runtime?: boolean; packet_uplink?: boolean }, host?: HostPlatform): HostCapabilities {
  return {
    ...caps,
    portable_runtime: caps.portable_runtime ?? (caps.provider === 'kvm' || linuxX64(host)),
    packet_uplink: caps.packet_uplink ?? host?.os === 'windows',
  }
}

// The only compatibility path for older reports without host capabilities.
export function hostCapabilities(host?: HostPlatform): HostCapabilities {
  if (host?.capabilities) return withPortableRuntime(host.capabilities, host)
  const windows = host?.os === 'windows'
  const whpx = windows && host?.arch !== 'arm64' && host?.whpx !== 'unsupported'
  const mac = host ? host.os === 'darwin' : typeof navigator !== 'undefined' && navigator.platform.startsWith('Mac')
  const linux = host ? host.os === 'linux' : typeof navigator !== 'undefined' && /linux/i.test(navigator.platform)
  const native = mac && host?.arch === 'arm64'
  const kvm = linuxX64(host)
  const ready = native ? host?.apple_virtualization?.ready : whpx && host?.whpx === 'ready'
  const provider: HostProvider = native ? 'apple_vz' : windows ? 'whpx' : kvm ? 'kvm' : 'none'
  return {
    provider,
    virtualization: ready ? 'ready' : kvm ? 'probing' : native || whpx ? 'not_ready' : 'unsupported',
    runner: native ? (ready ? 'ready' : 'not_ready') : kvm ? 'probing' : 'unsupported',
    update: windows ? 'automatic' : mac || linux ? 'manual' : 'unavailable',
    credentials: windows ? 'dpapi' : mac ? 'keychain' : kvm ? 'secret_service' : 'unsupported',
    cpu_affinity: windows, performance_cores: windows, processor_scheduling: windows,
    hypervisor_boot: whpx, defender: windows, native_menu: mac || linux, raw_disk: windows,
    vulkan: windows || kvm, windows_runtime: whpx, portable_runtime: kvm,
    hosted_ipsw: whpx && host?.arch === 'amd64', tray: windows, fullscreen_hotkey: windows,
    packet_uplink: windows,
  }
}

export function needsPortableRuntime(caps: HostCapabilities): boolean {
  return !!caps.portable_runtime || caps.windows_runtime
}

export function usesMacApplicationMenu(host: HostPlatform | undefined, caps: HostCapabilities): boolean {
  return caps.native_menu && (host ? host.os === 'darwin' : typeof navigator !== 'undefined' && navigator.platform.startsWith('Mac'))
}

export function hostIsReady(caps: HostCapabilities, hasRuntime: boolean): boolean {
  if (caps.virtualization !== 'ready') return false
  if (caps.provider === 'apple_vz') return caps.runner === 'ready'
  return !needsPortableRuntime(caps) || hasRuntime
}
