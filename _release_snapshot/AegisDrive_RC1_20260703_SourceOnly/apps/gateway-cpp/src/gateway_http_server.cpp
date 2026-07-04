#include "aegisdrive_gateway/gateway_http_server.hpp"

namespace aegisdrive {

GatewayHttpServer::GatewayHttpServer(const std::string& host, int port) : host_(host), port_(port) {
    routes_.initialize_identity();
    routes_.register_routes(server_);
}

int GatewayHttpServer::run() {
    return server_.listen(host_.c_str(), port_) ? 0 : 1;
}

}
