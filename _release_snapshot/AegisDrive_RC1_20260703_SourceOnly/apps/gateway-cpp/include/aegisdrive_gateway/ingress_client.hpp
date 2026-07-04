#pragma once

#include <string>

#include "../third_party/json.hpp"
#include "message_envelope.hpp"

namespace aegisdrive {

struct IngressSendResult {
    bool attempted = false;
    bool success = false;
    int http_status = 0;
    std::string error;
    std::string response_body;
};

class IngressClient {
public:
    IngressClient();
    bool enabled() const;
    IngressSendResult send(const VehicleEnvelopeInput& input) const;

private:
    std::string base_url_;
    std::string hmac_secret_;
    bool enabled_ = false;
};

}
