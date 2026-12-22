cmake_minimum_required(VERSION 3.16)
project(drone_autonomy)

set(CMAKE_CXX_STANDARD 17)
set(CMAKE_CXX_STANDARD_REQUIRED ON)
if(CMAKE_COMPILER_IS_GNUCXX OR CMAKE_CXX_COMPILER_ID MATCHES "Clang")
  add_compile_options(-Wall -Wextra -Wpedantic)
endif()

find_package(ament_cmake REQUIRED)
find_package(rclcpp REQUIRED)
find_package(px4_msgs REQUIRED)

# ENU <-> NED conversion. Pure C++, no ROS dependency.
add_library(frames src/frames.cpp)
target_include_directories(frames PUBLIC
  $<BUILD_INTERFACE:${CMAKE_CURRENT_SOURCE_DIR}/include>
  $<INSTALL_INTERFACE:include>)

# Targets still to come:
#   offboard_node (setpoint streaming, arm/takeoff/land)

install(DIRECTORY include/ DESTINATION include)
install(TARGETS frames EXPORT export_${PROJECT_NAME} DESTINATION lib)

if(BUILD_TESTING)
  find_package(ament_cmake_gtest REQUIRED)
  ament_add_gtest(test_frames test/test_frames.cpp)
  target_link_libraries(test_frames frames)
endif()

ament_package()
