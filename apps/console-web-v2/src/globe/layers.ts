export type GlobeLayerKey = 'servers' | 'vehicles' | 'security' | 'chain'

export interface GlobeLayerDefinition {
  key: GlobeLayerKey
  label: string
  shortLabel: string
  color: string
}

export const GLOBE_LAYERS: GlobeLayerDefinition[] = [
  { key: 'servers', label: 'Servers', shortLabel: 'Server nodes', color: '#34d399' },
  { key: 'vehicles', label: 'Vehicles', shortLabel: 'Vehicle nodes', color: '#16d8ff' },
  { key: 'security', label: 'Security', shortLabel: 'Security nodes', color: '#ff5364' },
  { key: 'chain', label: 'Chain', shortLabel: 'Chain nodes', color: '#a78bfa' }
]

export type GlobeLayerState = Record<GlobeLayerKey, boolean>

export const DEFAULT_GLOBE_LAYERS: GlobeLayerState = {
  servers: true,
  vehicles: false,
  security: false,
  chain: false
}

export type GlobeNodeKind = GlobeLayerKey
export type GlobeNodeStatus = 'ONLINE' | 'DEGRADED' | 'OFFLINE' | 'UNKNOWN'

export interface GlobeNode {
  id: string
  label: string
  kind: GlobeNodeKind
  status: GlobeNodeStatus
  lat: number | null
  lng: number | null
  countryId?: string
  region?: string
  observedAt?: string
}

export const GLOBE_STATUS_COLORS: Record<GlobeNodeStatus, string> = {
  ONLINE: '#34d399',
  DEGRADED: '#f6b73c',
  OFFLINE: '#ff5364',
  UNKNOWN: '#8797a8'
}
