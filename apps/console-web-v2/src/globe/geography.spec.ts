import { countries, generateLandParticles, landParticles, PARTICLE_CAP } from './geography'

describe('world geography foundation', () => {
  it('loads country boundaries from the bundled World Atlas topology', () => {
    expect(countries.length).toBeGreaterThan(150)
    expect(countries.every((country) => country.geometry.type === 'Polygon' || country.geometry.type === 'MultiPolygon')).toBe(true)
  })

  it('generates deterministic, bounded land particles', () => {
    const sampleA = generateLandParticles(64)
    const sampleB = generateLandParticles(64)
    expect(sampleA).toEqual(sampleB)
    expect(landParticles.length).toBeGreaterThan(1000)
    expect(landParticles.length).toBeLessThanOrEqual(PARTICLE_CAP)
  })
})
