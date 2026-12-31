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
