#pragma once

#include <string>
#include <vector>
#include <map>

namespace aegisdrive {

struct EvidenceEventRecord {
    std::string evidence_id;
    std::string event_hash;
    std::string event_type;
    std::string domain;
    std::string vehicle_id;
    std::string gateway_id;
    std::string payload_hash;
    std::string prev_event_hash;
    long long seq = 0;
    std::string local_status = "LOCAL_ONLY";
    std::string upload_status = "PENDING_UPLOAD";
    std::string anchor_status = "LOCAL_ONLY";
    std::string anchor_error;
    std::string tx_hash;
    long long block_number = 0;
    std::string created_at;
    bool duplicate = false;
};

struct EvidencePolicyConfig {
    int max_seq_gap = 1;
    bool enforce_seq_monotonic = true;
    bool detect_missing_events = true;
    bool detect_payload_tamper = true;
    bool detect_hash_tamper = true;
    bool detect_chain_break = true;
};

class EvidencePolicyEngine {
public:
    explicit EvidencePolicyEngine(const EvidencePolicyConfig& config = EvidencePolicyConfig{});

    struct ChainVerificationResult {
        bool valid = true;
        int mismatches = 0;
        std::string reason_code;
        std::string detail;
    };

    ChainVerificationResult verifyChain(const std::vector<EvidenceEventRecord>& events) const;

    struct EventVerificationResult {
        bool valid = true;
        std::string reason_code;
        std::string detail;
    };

    EventVerificationResult verifyEventHash(const EvidenceEventRecord& event) const;

    bool isDuplicatePayload(const std::string& payload_hash, const std::vector<std::string>& existing_hashes) const;

    static std::string computeEventHash(const EvidenceEventRecord& event);

    static std::string computePayloadHash(const std::string& payload_json);

    const EvidencePolicyConfig& config() const { return config_; }

private:
    EvidencePolicyConfig config_;
};

} // namespace aegisdrive
