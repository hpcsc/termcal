import { describe, expect, it } from 'vitest'
import { buildTag, runCli, scratchDir } from '../testUtils'

describe('the root command', () => {
  it('with no command, prints its commands and reads no input', async () => {
    const result = await runCli(scratchDir())

    expect(result.status).toBe(0)
    expect(result.stdout).toContain('print the tag termcal was built from')
    expect(result.stdout).toContain('replace termcal with the latest release')
  })
})

describe('termcal version', () => {
  it('prints the tag the binary was built with', async () => {
    const result = await runCli(scratchDir(), ['version'])

    expect(result.status).toBe(0)
    expect(result.stdout.trim()).toBe(buildTag())
  })

  it('--version prints the name and the tag', async () => {
    const result = await runCli(scratchDir(), ['--version'])

    expect(result.status).toBe(0)
    expect(result.stdout.trim()).toBe(`termcal version ${buildTag()}`)
  })
})
