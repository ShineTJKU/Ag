#pragma once

#include <string>
#include <vector>

namespace aegisdrive {

std::string sha256_hex(const std::string& input);
std::vector<unsigned char> sha256_bytes(const std::string& input);
std::string hmac_sha256_hex(const std::string& key, const std::string& message);

}
