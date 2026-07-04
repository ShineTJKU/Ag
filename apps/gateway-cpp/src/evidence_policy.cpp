#include "aegisdrive_gateway/evidence_policy.hpp"

#include "aegisdrive_gateway/hash_utils.hpp"
#include "aegisdrive_gateway/protocol/protocol_contract.hpp"

#include <algorithm>
#include <sstream>

namespace aegisdrive {

EvidencePolicyEngine::EvidencePolicyEngine(const EvidencePolicyConfig& config)
    : config_(config) {}

std::string EvidencePolicyEngine::computeEventHash(const EvidenceEventRecord& event) {
    // Protocol Contract v1 §8.1 event_hash (7-field formula):
    //   sha256_hex(protocol_version|vehicle_id|gateway_id|event_type|
    //              sequence_number|prev_event_hash|payload_hash)
    // This MUST match EvidenceEventFactory::create and the Go
    // protocol.EventHash so events are verifiable across C++/Go.
    return aegisdrive::protocol::EventHash(
        aegisdrive::protocol::kProtocolVersion,
        event.vehicle_id,
        event.gateway_id,
        event.event_type,
        event.seq,
        event.prev_event_hash,
        event.payload_hash
    );
}

std::string EvidencePolicyEngine::computePayloadHash(const std::string& payload_json) {
    // Protocol Contract v1 §8.1: sha256_hex(canonical_json(payload)).
    // Parse the string as JSON so canonical JSON sorts object keys. If parsing
    // fails, fall back to hashing the string literal via canonical JSON.
    try {
        auto parsed = nlohmann::json::parse(payload_json);
        return aegisdrive::protocol::PayloadHash(parsed);
    } catch (...) {
        return aegisdrive::protocol::PayloadHash(nlohmann::json(payload_json));
    }
}

EvidencePolicyEngine::EventVerificationResult EvidencePolicyEngine::verifyEventHash(const EvidenceEventRecord& event) const {
    EventVerificationResult result;
    auto computed = computeEventHash(event);
    if (computed != event.event_hash) {
        result.valid = false;
        result.reason_code = "HASH_MISMATCH";
        result.detail = "Computed event hash does not match stored event_hash";
    }
    return result;
}

bool EvidencePolicyEngine::isDuplicatePayload(const std::string& payload_hash, const std::vector<std::string>& existing_hashes) const {
    return std::find(existing_hashes.begin(), existing_hashes.end(), payload_hash) != existing_hashes.end();
}

EvidencePolicyEngine::ChainVerificationResult EvidencePolicyEngine::verifyChain(const std::vector<EvidenceEventRecord>& events) const {
    ChainVerificationResult result;

    if (events.empty()) {
        return result;
    }

    for (std::size_t i = 0; i < events.size(); ++i) {
        const auto& event = events[i];

        // Check hash tampering: recompute event_hash and compare
        if (config_.detect_hash_tamper) {
            auto computed_hash = computeEventHash(event);
            if (computed_hash != event.event_hash) {
                result.valid = false;
                ++result.mismatches;
                std::ostringstream detail;
                detail << "Event " << i << " (evidence_id=" << event.evidence_id
                       << "): computed hash does not match stored event_hash";
                result.reason_code = "HASH_TAMPER";
                result.detail = detail.str();
                return result;
            }
        }

        // Check chain continuity from event 1 onward
        if (i > 0) {
            const auto& prev_event = events[i - 1];

            if (config_.detect_chain_break) {
                if (event.prev_event_hash != prev_event.event_hash) {
                    result.valid = false;
                    ++result.mismatches;
                    std::ostringstream detail;
                    detail << "Event " << i << " (evidence_id=" << event.evidence_id
                           << "): prev_event_hash does not match previous event_hash";
                    result.reason_code = "CHAIN_BREAK";
                    result.detail = detail.str();
                    return result;
                }
            }

            // Check seq monotonicity
            if (config_.enforce_seq_monotonic) {
                if (event.seq <= prev_event.seq) {
                    result.valid = false;
                    ++result.mismatches;
                    std::ostringstream detail;
                    detail << "Event " << i << " (evidence_id=" << event.evidence_id
                           << "): seq " << event.seq << " <= previous seq " << prev_event.seq;
                    result.reason_code = "SEQ_NON_MONOTONIC";
                    result.detail = detail.str();
                    return result;
                }
            }

            // Check seq gaps
            if (config_.detect_missing_events) {
                long long gap = event.seq - prev_event.seq;
                if (gap > config_.max_seq_gap) {
                    result.valid = false;
                    ++result.mismatches;
                    std::ostringstream detail;
                    detail << "Event " << i << " (evidence_id=" << event.evidence_id
                           << "): seq gap " << gap << " exceeds max_seq_gap " << config_.max_seq_gap;
                    result.reason_code = "SEQ_GAP";
                    result.detail = detail.str();
                    return result;
                }
            }

            // Check gateway consistency
            if (event.gateway_id != prev_event.gateway_id) {
                result.valid = false;
                ++result.mismatches;
                std::ostringstream detail;
                detail << "Event " << i << " (evidence_id=" << event.evidence_id
                       << "): gateway_id '" << event.gateway_id
                       << "' differs from previous '" << prev_event.gateway_id << "'";
                result.reason_code = "GATEWAY_MISMATCH";
                result.detail = detail.str();
                return result;
            }
        }
    }

    return result;
}

} // namespace aegisdrive
