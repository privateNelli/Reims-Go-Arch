import assert from 'node:assert/strict'
import test from 'node:test'
import { loadTestModule } from './load-test-module.mjs'

const { describeHostKVM } = await loadTestModule(`export * from './lib/kvm'`)

test('Linux KVM hints name the missing, permission, firmware, and architecture reasons', () => {
  assert.equal(describeHostKVM('en-US', 'ready').tone, 'ok')
  assert.match(describeHostKVM('en-US', 'missing').hint, /\/dev\/kvm/)
  assert.match(describeHostKVM('en-US', 'permission').hint, /kvm group/)
  assert.match(describeHostKVM('zh-CN', 'no_virt').hint, /VT-x|SVM/)
  assert.match(describeHostKVM('en-US', 'unsupported').hint, /x86_64/)
  assert.equal(describeHostKVM('en-US', 'probing').hint, '')
})
