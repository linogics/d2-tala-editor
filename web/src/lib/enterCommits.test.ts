// @vitest-environment node
import { describe, expect, it, vi } from 'vitest'
import { enterCommits, modEnterCommits } from './fields'

const press = (key: string, shiftKey = false) => {
  const e = { key, shiftKey, isComposing: false, preventDefault: vi.fn(), currentTarget: { blur: vi.fn() } }
  enterCommits(e as unknown as KeyboardEvent)
  return { kept: e.preventDefault.mock.calls.length === 0, blurred: e.currentTarget.blur.mock.calls.length > 0 }
}

describe('enterCommits', () => {
  it('Enter applies, Shift+Enter and other keys type', () => {
    expect(press('Enter')).toEqual({ kept: false, blurred: true })
    expect(press('Enter', true)).toEqual({ kept: true, blurred: false })
    expect(press('a')).toEqual({ kept: true, blurred: false })
  })
})

describe('modEnterCommits', () => {
  it('only Ctrl or Cmd+Enter applies', () => {
    const run = (init: object) => {
      const e = { key: 'Enter', isComposing: false, preventDefault: vi.fn(), currentTarget: { blur: vi.fn() }, ...init }
      modEnterCommits(e as unknown as KeyboardEvent)
      return e.currentTarget.blur.mock.calls.length > 0
    }
    expect(run({})).toBe(false)
    expect(run({ shiftKey: true })).toBe(false)
    expect(run({ ctrlKey: true })).toBe(true)
    expect(run({ metaKey: true })).toBe(true)
  })
})
