import { parseSecurityEvents } from '@/api/security'
import { buildSecurityViewModel } from '@/view-models/security'
/** Development browser QA fixture. Never a production fallback. */
export function createSecurityQaFixture() { return buildSecurityViewModel(parseSecurityEvents({ data: [
  { timestamp: '2026-08-16T07:58:00Z', vehicle_id: 'veh-m2-bound', gateway_id: 'gw-ap-01', event_type: 'gateway_trust_check', result: 'PASS', risk_level: 'LOW', message: 'Gateway trust check completed' },
  { timestamp: '2026-08-16T07:42:00Z', vehicle_id: 'veh-m2-pending', gateway_id: 'gw-eu-07', event_type: 'unauthorized_command', result: 'FAILED', risk_level: 'HIGH', message: 'Unauthorized command rejected' },
  { timestamp: '2026-08-16T07:30:00Z', vehicle_id: 'veh-m2-bound', gateway_id: 'gw-ap-01', event_type: 'certificate_check', result: 'PARTIAL', risk_level: 'MEDIUM', message: 'Certificate freshness requires review' },
  { timestamp: '2026-08-16T07:18:00Z', vehicle_id: 'veh-m2-pending', gateway_id: 'gw-eu-07', event_type: 'evidence_anchor', result: 'PENDING', risk_level: 'LOW', message: 'Evidence anchor receipt pending' }
] })) }
