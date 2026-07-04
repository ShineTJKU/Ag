#include "aegisdrive_gateway/evidence_event_factory.hpp"

#include "aegisdrive_gateway/hash_utils.hpp"
#include "aegisdrive_gateway/protocol/protocol_contract.hpp"

namespace aegisdrive {

EvidenceEventRecord EvidenceEventFactory::create(const EvidenceEventInput& input, const std::string& previous_hash, bool /*chain_online*/, const std::vector<std::string>& existing_payload_hashes) const {
    EvidenceEventRecord record;
    for (const auto& item : existing_payload_hashes) {
        if (item == input.payload_hash) {
            record.duplicate = true;
            break;
        }
    }
    record.prev_event_hash = previous_hash.empty() ? aegisdrive::protocol::kFirstEventPrevHash : previous_hash;
    // Protocol Contract v1 §8.1 event_hash (7-field formula):
    //   sha256_hex(protocol_version|vehicle_id|gateway_id|event_type|
    //              sequence_number|prev_event_hash|payload_hash)
    // Old events that already carry event_hash are NOT re-hashed; this factory
    // only computes new event_hash for freshly created events.
    record.event_hash = aegisdrive::protocol::EventHash(
        aegisdrive::protocol::kProtocolVersion,
        input.vehicle_id,
        input.gateway_id,
        input.event_type,
        input.seq,
        record.prev_event_hash,
        input.payload_hash
    );
    record.evidence_id = "evd-" + record.event_hash.substr(0, 12);
    record.local_status = "LOCAL_ONLY";
    record.upload_status = "PENDING_UPLOAD";
    record.anchor_status = "LOCAL_ONLY";
    record.seq = input.seq;
    record.payload_hash = input.payload_hash;
    return record;
}

} // namespace aegisdrive
