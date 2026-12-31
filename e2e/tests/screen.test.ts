import { chmodSync, readFileSync, writeFileSync } from 'node:fs'
import { join } from 'node:path'
import { describe, expect, it } from 'vitest'
import { openCli, runCli, scratchDir } from '../testUtils'

// Bubble Tea asks the terminal for its background colour and waits 5 seconds for the answer. The emulator
// never answers, and Bubble Tea does not ask when TERM starts with tmux.
const env = { TERM: 'tmux-256color' }

describe('the calendar screen', () => {
  it('shows the week, and q quits', async () => {
    const session = await openCli(scratchDir(), ['--sample'], env)

    await session.waitForText('Sample events')
    expect(await session.text()).toContain('Stand-up')

    await session.press('q')
    await session.waitForText('EXIT:0')
  })

  it('opens the meeting link in the browser', async () => {
    const dir = scratchDir()
    for (const browser of ['open', 'xdg-open']) {
      writeFileSync(join(dir, browser), `#!/bin/sh\nprintf '%s' "$1" >'${dir}/opened'\n`)
      chmodSync(join(dir, browser), 0o755)
    }
    const session = await openCli(dir, ['--sample'], { ...env, PATH: `${dir}:${process.env.PATH}` })
    await session.waitForText('Sample events')

    // Only a weekday has a sample meeting, and Monday is always in this week.
    await session.type(']')
    for (let day = 0; day < 7 && !(await session.text()).includes('o opens it.'); day++) {
      await session.type('h')
      await session.waitForText('Event')
    }
    await session.type('o')

    await session.waitForText('in your browser.')
    expect(readFileSync(join(dir, 'opened'), 'utf8')).toMatch(/^https:\/\/meet\.google\.com\//)
  })

  it('deletes the marked events only after y', async () => {
    const session = await openCli(scratchDir(), ['--sample'], env)
    await session.waitForText('Sample events')

    // Go to next week, so that the test does not depend on the weekday on which it runs.
    await session.type(']d')
    await session.waitForText('No marked events')
    await session.type('A')
    await session.waitForText(/\d+ marked/)
    await session.type('x')
    await session.waitForText('There is no undo in termcal.')
    await session.press('y')

    await session.waitForText(/\d+ events? deleted\./)
    await session.waitForText('No marked events')
  })
})

describe('an unknown command', () => {
  it('is an error', async () => {
    const result = await runCli(scratchDir(), ['delte'])

    expect(result.status).toBe(1)
    expect(result.stdout + result.stderr).toContain('termcal has no command "delte"')
  })
})
