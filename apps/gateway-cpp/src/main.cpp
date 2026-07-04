#include <cstdlib>
#include <string>

#include "aegisdrive_gateway/gateway_http_server.hpp"

int main() {
    const char* host = std::getenv("AEGIS_GATEWAY_HOST");
    const char* port_value = std::getenv("AEGIS_GATEWAY_PORT");
    const std::string bind_host = host ? host : "0.0.0.0";
    const int bind_port = port_value ? std::stoi(port_value) : 8200;
    aegisdrive::GatewayHttpServer server(bind_host, bind_port);
    return server.run();
}
