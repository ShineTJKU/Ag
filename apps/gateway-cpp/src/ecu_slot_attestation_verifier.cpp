#include "aegisdrive_gateway/ecu_slot_attestation_verifier.hpp"

namespace aegisdrive {

bool EcuSlotAttestationVerifier::verify(const std::string& manifest_package_hash, const std::string& attested_package_hash) const {
    return !manifest_package_hash.empty() && manifest_package_hash == attested_package_hash;
}

}
