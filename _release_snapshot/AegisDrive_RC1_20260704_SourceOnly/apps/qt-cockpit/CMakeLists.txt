cmake_minimum_required(VERSION 3.16)
project(aegisdrive_qt_cockpit LANGUAGES CXX)

set(CMAKE_CXX_STANDARD 17)
set(CMAKE_CXX_STANDARD_REQUIRED ON)
set(CMAKE_AUTOMOC ON)

find_package(Qt6 COMPONENTS Core Quick QuickControls2 Network QUIET)
if(NOT Qt6_FOUND)
  find_package(Qt5 COMPONENTS Core Quick Network REQUIRED)
endif()

add_executable(aegisdrive_qt_cockpit
  src/main.cpp
  src/api_client.cpp
  src/api_client.hpp
)

if(Qt6_FOUND)
  target_link_libraries(aegisdrive_qt_cockpit PRIVATE Qt6::Core Qt6::Quick Qt6::QuickControls2 Qt6::Network)
else()
  target_link_libraries(aegisdrive_qt_cockpit PRIVATE Qt5::Core Qt5::Quick Qt5::Network)
endif()

target_compile_definitions(aegisdrive_qt_cockpit PRIVATE
  AEGIS_QML_DIR="${CMAKE_CURRENT_SOURCE_DIR}/qml"
)
