#pragma once

#include <string>

namespace aegisdrive {

class EcuSlotAttestationVerifier {
public:
    bool verify(const std::string& manifest_package_hash, const std::string& attested_package_hash) const;
};

}
