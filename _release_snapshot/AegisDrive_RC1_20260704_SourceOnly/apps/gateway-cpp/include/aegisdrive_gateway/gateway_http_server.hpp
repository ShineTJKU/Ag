#pragma once

#include <string>

#include "../third_party/httplib.h"
#include "gateway_api_routes.hpp"

namespace aegisdrive {

class GatewayHttpServer {
public:
    GatewayHttpServer(const std::string& host, int port);
    int run();

private:
    std::string host_;
    int port_;
    httplib::Server server_;
    GatewayApiRoutes routes_;
};

}
