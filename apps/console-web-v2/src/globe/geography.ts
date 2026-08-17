import { geoCentroid, geoContains } from 'd3-geo'
import { feature } from 'topojson-client'
import type { Feature, FeatureCollection, MultiPolygon, Polygon } from 'geojson'
import type { Topology } from 'topojson-specification'
import worldTopology from 'world-atlas/countries-110m.json'

export const PARTICLE_CAP = 18000

export interface CountryProperties {
  name: string
  numericId: string
}

export type CountryFeature = Feature<Polygon | MultiPolygon, CountryProperties> & {
  id: string
  centroid: [number, number]
}

export type ParticlePoint = {
  lat: number
  lng: number
}

const topology = worldTopology as unknown as Topology
const countriesObject = topology.objects.countries

const converted = feature(topology, countriesObject) as FeatureCollection<Polygon | MultiPolygon, { name?: string }>

export const countries: CountryFeature[] = converted.features
  .filter((country) => country.geometry.type === 'Polygon' || country.geometry.type === 'MultiPolygon')
  .map((country, index) => {
    const id = String(country.id ?? `${index + 1}`)
    const name = country.properties?.name ?? 'Unnamed country'
    const normalized = {
      ...country,
      id,
      properties: { name, numericId: id },
      centroid: geoCentroid(country) as [number, number]
    } as CountryFeature
    return normalized
  })

const countryCollection: FeatureCollection<Polygon | MultiPolygon, CountryProperties> = {
  type: 'FeatureCollection',
  features: countries
}

/**
 * Generates a deterministic land-point lattice. It is deliberately bounded so
 * the globe remains responsive on the console's lower-end operator hardware.
 */
export function generateLandParticles(cap = PARTICLE_CAP): ParticlePoint[] {
  const particles: ParticlePoint[] = []
  const latitudeStep = 1.9

  for (let lat = -82; lat <= 84 && particles.length < cap; lat += latitudeStep) {
    const longitudeStep = Math.max(1.8, latitudeStep / Math.max(0.23, Math.cos((lat * Math.PI) / 180)))
    for (let lng = -180; lng < 180 && particles.length < cap; lng += longitudeStep) {
      if (geoContains(countryCollection, [lng, lat])) {
        particles.push({ lat: Number(lat.toFixed(3)), lng: Number(lng.toFixed(3)) })
      }
    }
  }

  return particles
}

export const landParticles = generateLandParticles()

export function findCountryById(id: string | null | undefined): CountryFeature | null {
  if (!id) return null
  return countries.find((country) => country.id === id) ?? null
}

export function findCountryAt(lat: number, lng: number): CountryFeature | null {
  return countries.find((country) => geoContains(country, [lng, lat])) ?? null
}
