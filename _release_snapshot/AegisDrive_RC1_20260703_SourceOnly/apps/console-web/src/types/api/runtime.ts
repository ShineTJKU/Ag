export type RuntimeStatus = 'PASS' | 'FAIL' | 'PARTIAL' | 'SKIPPED' | 'EMPTY' | 'CLEARED'

export interface ServiceProbe {
  name: string
  kind: string
  status: RuntimeStatus
  critical?: boolean
  url?: string
  latency_ms?: number
  http_status?: number
  error?: string
  details?: Record<string, unknown>
}

export interface RuntimeMatrix {
  status: RuntimeStatus
  profile?: string
  services: ServiceProbe[]
  checked_at: string
  reports_dir?: string
}

export interface V2xCandidate {
  candidate_id: string
  event_type: string
  support_count: number
  node_count: number
  threshold: number
  status: RuntimeStatus | 'PENDING' | 'CONFIRMED' | 'DENIED'
  sources: string[]
  last_seen_at?: string
}

export interface V2xCandidateState {
  status: RuntimeStatus
  candidates: V2xCandidate[]
  support_count: number
  node_count: number
  threshold: number
  cleared_at?: string | null
}

export interface DigitalKeyState {
  status: RuntimeStatus
  grants: Record<string, unknown>[]
  bindings: Record<string, unknown>[]
  revocations: Record<string, unknown>[]
  summary: {
    authorized: number
    revoked: number
    expired: number
    bindings: number
  }
}

export interface DeploymentStatus {
  status: RuntimeStatus
  checks: Array<{
    name: string
    path: string
    status: RuntimeStatus
    error?: string
    size_bytes?: number
    modified_at?: string
  }>
  reports_dir?: string
}

export interface TestRunSummary {
  name: string
  status: RuntimeStatus
  checks: number
  passed: number
  failed: number
  partial: number
  skipped: number
  report_path?: string
  evidence_path?: string
}

export interface TestRunsResponse {
  status: RuntimeStatus
  runs: TestRunSummary[]
  source_dirs: string[]
}
