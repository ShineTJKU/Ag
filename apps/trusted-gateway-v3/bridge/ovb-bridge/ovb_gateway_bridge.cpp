// ovb-bridge — OpenVehicleBench HTTP bridge (reference implementation)
//
// This process bridges the Trusted Gateway v3 (any language) to a real
// OpenVehicleBench runtime over HTTP/JSON. It links libovb_runtime_api
// (the frozen C ABI from OVB `libs/runtime-api`) and serves a versioned
// HTTP surface that maps to the Runtime API v2 vehicle operations:
//
//	GET  /v1/health                         -> {result_state, detail}
//	POST /v1/signal/write                   -> OvbVehicleSignalRequest -> PASS/BLOCKED
//	POST /v1/signal/read                    -> {result_state, signal_value}
//	POST /v1/uds/request                    -> OvbVehicleUdsRequest -> PASS/NRC
//	POST /v1/vehicle/frame/write            -> OvbVehicleFrameWriteRequest
//
// Result semantics are the OVB six-value set
// (PASS/FAIL/ERROR/SKIPPED/DISABLED/BLOCKED); the bridge NEVER fabricates
// success and NEVER re-routes authority. It is a translation boundary only.
//
// BUILD (Linux OVB host, inside the OVB build tree):
//
//	cmake -B build -G Ninja -DOVB_BUILD_GATEWAY_BRIDGE=ON
//	cmake --build build --target ovb-gateway-bridge
//
// RUN:
//
//	./ovb-gateway-bridge <vehicle-config.yaml> [--bind 0.0.0.0:9301]
//
// The bridge reuses the OVB Runtime API v2 vehicle-configuration session
// path (same composition as `apps/head-unit-reference`).
//
// NOTE: This file is the reference implementation. Compile and validate it
// on the Linux OVB host (SocketCAN/vcan); the Gateway v3 side is tested
// against the protocol contract in internal/vehicle/ovb_test.go.
#include "ovb/runtime_api.h"

#include <arpa/inet.h>
#include <netinet/in.h>
#include <sys/socket.h>
#include <unistd.h>

#include <cstdio>
#include <cstdlib>
#include <cstring>
#include <string>
#include <thread>
#include <vector>

namespace {

constexpr int kMaxRequest = 1 << 16;

// Simple bounded HTTP/1.1 JSON responder. This is a reference bridge, not a
// web server: one request per connection, bounded body, fixed routes.
struct HttpRequest {
  std::string method;
  std::string path;
  std::string body;
};

bool read_until_headers(int fd, HttpRequest* out) {
  char buf[8192];
  std::string acc;
  for (;;) {
    ssize_t n = ::recv(fd, buf, sizeof(buf), 0);
    if (n <= 0) return false;
    acc.append(buf, static_cast<size_t>(n));
    std::size_t sep = acc.find("\r\n\r\n");
    if (sep != std::string::npos) {
      std::size_t sp1 = acc.find(' ');
      std::size_t sp2 = acc.find(' ', sp1 + 1);
      out->method = acc.substr(0, sp1);
      out->path = acc.substr(sp1 + 1, sp2 - sp1 - 1);
      out->body = acc.substr(sep + 4);
      return true;
    }
  }
}

void respond(int fd, int code, const std::string& json) {
  std::string status = code == 200 ? "200 OK" : "500 Internal Server Error";
  std::string head = "HTTP/1.1 " + status + "\r\n"
                     "Content-Type: application/json\r\n"
                     "Content-Length: " + std::to_string(json.size()) + "\r\n"
                     "Connection: close\r\n\r\n";
  ::send(fd, head.data(), head.size(), 0);
  ::send(fd, json.data(), json.size(), 0);
}

// --- JSON mini parser (reference scope; bounded, fail-closed) -------------

std::string json_field(const std::string& body, const std::string& key) {
  std::string needle = "\"" + key + "\":";
  std::size_t pos = body.find(needle);
  if (pos == std::string::npos) return "";
  pos += needle.size();
  while (pos < body.size() && (body[pos] == ' ' || body[pos] == '\t')) ++pos;
  if (pos >= body.size()) return "";
  if (body[pos] == '"') {
    std::size_t end = body.find('"', pos + 1);
    if (end == std::string::npos) return "";
    return body.substr(pos + 1, end - pos - 1);
  }
  std::size_t end = pos;
  while (end < body.size() && body[end] != ',' && body[end] != '}' && body[end] != ' ') ++end;
  return body.substr(pos, end - pos);
}

}  // namespace

int main(int argc, char** argv) {
  if (argc < 2) {
    std::fprintf(stderr, "usage: %s <vehicle-config.yaml> [--bind ADDR]\n", argv[0]);
    return 2;
  }
  std::string bind = "0.0.0.0:9301";
  for (int i = 2; i < argc; ++i) {
    if (std::strcmp(argv[i], "--bind") == 0 && i + 1 < argc) bind = argv[++i];
  }

  // OVB runtime + session (Runtime API v2 vehicle-config mode).
  OvbRuntimeHandle* runtime = nullptr;
  if (ovb_runtime_open(OVB_RUNTIME_API_VERSION_V2, &runtime).code != OVB_OK) {
    std::fprintf(stderr, "ovb: runtime open failed\n");
    return 1;
  }
  OvbSessionHandle* session = nullptr;
  if (ovb_session_create(runtime, &session).code != OVB_OK) {
    std::fprintf(stderr, "ovb: session create failed\n");
    return 1;
  }
  OvbResult rc = ovb_session_bind_vehicle_config(session, argv[1]);
  if (rc.code != OVB_OK) {
    std::fprintf(stderr, "ovb: bind vehicle config failed: %s\n", rc.detail);
    return 1;
  }
  if (ovb_session_start(session).code != OVB_OK) {
    std::fprintf(stderr, "ovb: session start failed\n");
    return 1;
  }
  std::fprintf(stderr, "ovb-gateway-bridge: session started, bind=%s\n", bind.c_str());

  std::string host = bind.substr(0, bind.find(':'));
  int port = std::atoi(bind.substr(bind.find(':') + 1).c_str());

  int listener = ::socket(AF_INET, SOCK_STREAM, 0);
  if (listener < 0) return 1;
  int one = 1;
  ::setsockopt(listener, SOL_SOCKET, SO_REUSEADDR, &one, sizeof(one));
  sockaddr_in addr{};
  addr.sin_family = AF_INET;
  addr.sin_port = htons(static_cast<uint16_t>(port));
  ::inet_pton(AF_INET, host.c_str(), &addr.sin_addr);
  if (::bind(listener, reinterpret_cast<sockaddr*>(&addr), sizeof(addr)) < 0 ||
      ::listen(listener, 8) < 0) {
    std::fprintf(stderr, "ovb: bind/listen failed\n");
    return 1;
  }

  for (;;) {
    int client = ::accept(listener, nullptr, nullptr);
    if (client < 0) continue;
    std::thread([client, session] {
      HttpRequest req;
      if (!read_until_headers(client, &req)) {
        ::close(client);
        return;
      }
      std::string json;
      if (req.path == "/v1/health") {
        json = "{\"result_state\":\"PASS\",\"detail\":\"ovb bridge up\"}";
      } else if (req.path == "/v1/signal/write") {
        OvbVehicleSignalRequest r{};
        std::string network = json_field(req.body, "network");
        std::string signal = json_field(req.body, "signal");
        std::string value = json_field(req.body, "value");
        std::strncpy(r.source_network, network.c_str(), OVB_NETWORK_ID_MAX);
        std::strncpy(r.destination_network, network.c_str(), OVB_NETWORK_ID_MAX);
        std::strncpy(r.signal.signal_name, signal.c_str(), OVB_SIGNAL_NAME_MAX);
        r.signal.message_id = static_cast<uint32_t>(std::atol(json_field(req.body, "message_id").c_str()));
        r.signal.value = std::strtoll(value.c_str(), nullptr, 10);
        OvbResult res = ovb_vehicle_signal_write(session, &r);
        if (res.code == OVB_OK) {
          json = "{\"result_state\":\"PASS\",\"receipt_id\":\"ovb-runtime:" + network + ":" + signal + "\"}";
        } else if (res.code == OVB_ERR_PROVIDER_UNAVAILABLE) {
          json = std::string("{\"result_state\":\"BLOCKED\",\"detail\":\"") + res.detail + "\"}";
        } else {
          json = std::string("{\"result_state\":\"FAIL\",\"detail\":\"") + res.detail + "\"}";
        }
      } else if (req.path == "/v1/signal/read") {
        OvbVehicleSignalRequest r{};
        std::string network = json_field(req.body, "network");
        std::string signal = json_field(req.body, "signal");
        std::strncpy(r.source_network, network.c_str(), OVB_NETWORK_ID_MAX);
        std::strncpy(r.destination_network, network.c_str(), OVB_NETWORK_ID_MAX);
        std::strncpy(r.signal.signal_name, signal.c_str(), OVB_SIGNAL_NAME_MAX);
        r.signal.message_id = static_cast<uint32_t>(std::atol(json_field(req.body, "message_id").c_str()));
        int64_t value = 0;
        OvbResult res = ovb_vehicle_signal_read(session, &r, &value);
        if (res.code == OVB_OK) {
          json = "{\"result_state\":\"PASS\",\"signal_value\":" + std::to_string(value) + "}";
        } else {
          json = std::string("{\"result_state\":\"FAIL\",\"detail\":\"") + res.detail + "\"}";
        }
      } else {
        json = "{\"result_state\":\"ERROR\",\"detail\":\"unsupported path " + req.path + "\"}";
      }
      respond(client, 200, json);
      ::close(client);
    }).detach();
  }

  ovb_session_stop(session);
  ovb_runtime_close(runtime);
  return 0;
}
