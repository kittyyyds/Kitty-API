import { describe, expect, it } from 'vitest'
import { readFileSync, existsSync } from 'node:fs'
import { resolve } from 'node:path'
import { resolveBrandDisplayName } from '../branding'

describe('shared editorial branding and theme', () => {
 it.each(['',undefined,'Sub2API','Kitty Code','Kitty API'])('maps legacy name %s to Kitty奇妙屋', name => {
  expect(resolveBrandDisplayName(name)).toBe('Kitty奇妙屋')
 })
 it('preserves a genuinely custom configured name',()=>expect(resolveBrandDisplayName('My Studio')).toBe('My Studio'))
 it('ships self-hosted fonts with all referenced subsets and licenses',()=>{
  const css=readFileSync(resolve('public/fonts/editorial-fonts.css'),'utf8')
  for(const family of ['Inter','Noto Serif SC','JetBrains Mono']) expect(css).toContain(`font-family: '${family}'`)
  expect(css).not.toContain('https://fonts.gstatic.com')
  for(const match of css.matchAll(/url\(([^)]+)\)/g)) expect(existsSync(resolve('public', match[1].replace(/^\//,'')))).toBe(true)
  for(const family of ['inter','notoserifsc','jetbrainsmono']) expect(readFileSync(resolve(`public/fonts/${family}-OFL.txt`),'utf8')).toContain('SIL OPEN FONT LICENSE')
 })
 it('pairs inverse surface colors and respects reduced motion',()=>{
  const theme=readFileSync(resolve('src/styles/kitty-studio.css'),'utf8')
  const pages=readFileSync(resolve('src/styles/kitty-account-pages.css'),'utf8')
  expect(theme).toContain('--studio-ticket-bg: #ecece2;')
  expect(theme).toContain('--studio-ticket-fg: #20211d;')
  expect(pages).toContain('color: var(--studio-ticket-fg)')
  expect(pages).toContain('@media (prefers-reduced-motion: reduce)')
  expect(pages).toContain('.studio-monitor-signal__scanner { animation: none; display: none; }')
 })
})
