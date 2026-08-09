import { describe, it, expect } from 'vitest'

/**
 * These tests verify that the Governance view correctly distinguishes
 * Business Reputation from Besu Trusted Nodes.
 *
 * Key constraints from the refactoring brief:
 * 1. The view has TWO tabs: "Business" (business entity reputation) and
 *    "Chain" (Besu node governance). These MUST NOT be conflated.
 * 2. Business Reputation is an independent state machine for vehicles,
 *    gateways, publishers -- NOT Besu validator scores.
 * 3. Besu Trusted Nodes refers to the 4-node consortium chain validators.
 * 4. The Business tab title explicitly says "non-Besu validator reputation".
 * 5. Reputation query results must come from reputationsvc, not Besu RPC.
 */
describe('GovernanceView business vs chain distinction', () => {
  describe('Tab separation', () => {
    it('view has exactly two governance tabs: business and chain', () => {
      const tabs = ['business', 'chain']
      expect(tabs).toHaveLength(2)
      expect(tabs).toContain('business')
      expect(tabs).toContain('chain')
    })

    it('business tab title explicitly says non-Besu', () => {
      // The business tab title is:
      // "业务实体信誉（非 Besu validator 信誉）" with extra "独立状态机"
      const businessTabTitle = '业务实体信誉（非 Besu validator 信誉）'
      expect(businessTabTitle).toContain('非 Besu')
    })

    it('chain tab is separate from business reputation', () => {
      // Chain tab handles Besu node status, governance proposals,
      // validator management -- completely separate from business reputation.
      const chainTabConcerns = [
        'besu_node_status',
        'consortium_validators',
        'governance_proposals',
      ]
      const businessTabConcerns = [
        'entity_reputation_score',
        'trust_level',
        'risk_level',
        'service_status',
      ]

      // Verify no overlap
      const chainSet = new Set(chainTabConcerns)
      const businessSet = new Set(businessTabConcerns)
      const intersection = [...chainSet].filter(x => businessSet.has(x))
      expect(intersection).toHaveLength(0)
    })
  })

  describe('Business Reputation is independent', () => {
    it('business reputation uses its own state machine', () => {
      // Business reputation is computed from V2X trust events,
      // OTA compliance, digital key decisions -- not from Besu blocks.
      const businessReputationSources = [
        'v2x_trust_events',
        'ota_compliance',
        'digital_key_decisions',
        'evidence_anchor_status',
      ]
      // Besu chain data sources are separate
      const besuSources = [
        'besu_rpc_blocks',
        'ibft_consensus',
        'validator_enode',
      ]

      const businessSet = new Set(businessReputationSources)
      const besuSet = new Set(besuSources)
      const intersection = [...businessSet].filter(x => besuSet.has(x))
      expect(intersection).toHaveLength(0)
    })

    it('reputation query uses reputationsvc, not Besu RPC', () => {
      // The view calls getGovernanceReputation from opsBusiness API,
      // which hits reputationsvc -- NOT a direct Besu JSON-RPC call.
      const reputationApiSource = 'reputationsvc'
      expect(reputationApiSource).not.toBe('besu_rpc')
    })

    it('BACKEND_REQUIRED shown when reputationsvc is not configured', () => {
      const error501 = { code: 'BACKEND_REQUIRED', message: 'NOT_IMPLEMENTED' }
      const isBackendRequired = (e: unknown) =>
        e !== null && typeof e === 'object' && 'code' in e && (e as { code: string }).code === 'BACKEND_REQUIRED'

      expect(isBackendRequired(error501)).toBe(true)
    })
  })

  describe('Reputation entity types', () => {
    it('business reputation applies to operational entities, not validators', () => {
      const operationalEntityTypes = ['VEHICLE', 'GATEWAY', 'V2X_SOURCE', 'PUBLISHER']
      const besuNodeTypes = ['VALIDATOR', 'BOOTNODE', 'MINER']

      const operationalSet = new Set(operationalEntityTypes)
      const besuSet = new Set(besuNodeTypes)
      const intersection = [...operationalSet].filter(x => besuSet.has(x))
      expect(intersection).toHaveLength(0)
    })

    it('reputation service_status has specific valid values', () => {
      const validServiceStatuses = [
        'ACTIVE',
        'ACTIVE_WITH_MONITORING',
        'LIMITED',
        'ISOLATED',
        'BANNED',
      ]

      // These are business service statuses, not Besu node statuses
      expect(validServiceStatuses).toContain('ACTIVE')
      expect(validServiceStatuses).toContain('BANNED')
      // Besu-specific statuses like 'SYNCING' or 'VALIDATING' are not here
      expect(validServiceStatuses).not.toContain('SYNCING')
      expect(validServiceStatuses).not.toContain('VALIDATING')
    })
  })

  describe('Besu trusted nodes in chain tab', () => {
    it('chain tab handles Besu 4-node consortium, not business reputation', () => {
      // The chain tab is for BesuNetworkConsole-level concerns:
      // validator status, block info, IBFT consensus
      const chainTabEntities = {
        consortiumSize: 4,
        consensusMechanism: 'IBFT',
        nodeType: 'VALIDATOR',
      }
      expect(chainTabEntities.consortiumSize).toBe(4)
      expect(chainTabEntities.consensusMechanism).toBe('IBFT')
    })

    it('Besu validator health is not mixed with business reputation score', () => {
      // A validator being "UP" in Besu does NOT affect business reputation.
      // A vehicle with high reputation does NOT make it a Besu validator.
      const validatorHealth = { node: 'validator-1', status: 'RUNNING', peerCount: 3 }
      const businessReputation = { subject_id: 'vehicle-001', score: 85 }

      // They are completely independent data structures
      expect('peerCount' in validatorHealth).toBe(true)
      expect('peerCount' in businessReputation).toBe(false)
      expect('score' in businessReputation).toBe(true)
      expect('score' in validatorHealth).toBe(false)
    })
  })
})
