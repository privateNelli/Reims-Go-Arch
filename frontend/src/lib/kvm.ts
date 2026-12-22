import '../i18n/domains/settings.gen'
import { I18nKey, t } from '../i18n'
import type { Locale } from '../types'

export function describeHostKVM(locale: Locale, kvm: string | undefined): {
  short: string
  hint: string
  tone: 'ok' | 'warn'
} {
  const tr = (k: I18nKey) => t(locale, k)
  switch (kvm) {
    case 'ready':
      return { short: tr('hostReady'), hint: '', tone: 'ok' }
    case 'missing':
      return { short: tr('kvmMissingShort'), hint: tr('kvmMissing'), tone: 'warn' }
    case 'permission':
      return { short: tr('kvmPermissionShort'), hint: tr('kvmPermission'), tone: 'warn' }
    case 'no_virt':
      return { short: tr('kvmNoVirtShort'), hint: tr('kvmNoVirt'), tone: 'warn' }
    case 'unsupported':
      return { short: tr('kvmUnsupportedShort'), hint: tr('kvmUnsupported'), tone: 'warn' }
    case 'probing':
    case undefined:
    case '':
      return { short: tr('hostProbing'), hint: '', tone: 'warn' }
    default:
      return { short: tr('hostNeedsAction'), hint: tr('kvmMissing'), tone: 'warn' }
  }
}
