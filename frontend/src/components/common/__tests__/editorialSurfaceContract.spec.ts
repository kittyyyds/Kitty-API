import { readFileSync } from 'node:fs'
import { resolve } from 'node:path'
import { parse } from 'postcss'
import { describe, expect, it } from 'vitest'

const styles = readFileSync(resolve(process.cwd(), 'src/styles/kitty-studio.css'), 'utf8')
const choices = readFileSync(resolve(process.cwd(), 'src/styles/kitty-choice-surfaces.css'), 'utf8')
const sheet = parse(styles)

describe('shared dialog theme contract', () => {
  it.each(['overlay', 'content', 'header', 'body', 'footer', 'title'])(
    'has one canonical top-level modal-%s rule, including grouped selectors',
    name => {
      const matches: string[] = []
      sheet.walkRules(rule => {
        if (rule.parent?.type === 'root' && rule.selectors.includes(`.modal-${name}`)) matches.push(rule.selector)
      })
      expect(matches).toHaveLength(1)
    }
  )

  it('uses theme tokens rather than a separate dark dialog surface', () => {
    expect(styles).toContain('background: var(--studio-overlay)')
    expect(styles).not.toMatch(/(?:html\.dark|\.dark) \.modal-content\s*\{/)
    expect(styles).toContain('border-radius: var(--studio-radius-dialog)')
  })

  it('does not replace shared modal typography in legacy or key-only rules', () => {
    expect(styles).not.toMatch(/\.modal-header h3\s*,/)
    expect(choices).not.toMatch(/\.studio-key-dialog \.modal-title\s*\{/)
  })
})
