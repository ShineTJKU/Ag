# ovb-gateway-bridge — CMake target for the OVB HTTP bridge

# Add this file to the OVB build by including it from the OVB root
# CMakeLists (or copying the target into an OVB app). It links the frozen
# Runtime API C ABI (libovb_runtime_api) and depends on the OVB libs.

cmake_minimum_required(VERSION 3.25)

add_executable(ovb-gateway-bridge
  ovb_gateway_bridge.cpp
)

target_include_directories(ovb-gateway-bridge PRIVATE
  ${CMAKE_CURRENT_SOURCE_DIR}
)

target_link_libraries(ovb-gateway-bridge PRIVATE
  OpenVehicleBench::runtime_api
)

target_compile_features(ovb-gateway-bridge PRIVATE cxx_std_20)
if(UNIX)
  target_link_libraries(ovb-gateway-bridge PRIVATE pthread)
endif()
