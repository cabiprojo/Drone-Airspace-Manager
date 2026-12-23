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

# Setpoint streaming to PX4 (arm/takeoff/land to come).
add_executable(offboard_node src/offboard_node.cpp src/offboard_main.cpp)
target_link_libraries(offboard_node frames)
ament_target_dependencies(offboard_node rclcpp px4_msgs)

install(DIRECTORY include/ DESTINATION include)
install(TARGETS frames EXPORT export_${PROJECT_NAME} DESTINATION lib)
install(TARGETS offboard_node DESTINATION lib/${PROJECT_NAME})

if(BUILD_TESTING)
  find_package(ament_cmake_gtest REQUIRED)
  ament_add_gtest(test_frames test/test_frames.cpp)
  target_link_libraries(test_frames frames)
endif()

ament_package()
