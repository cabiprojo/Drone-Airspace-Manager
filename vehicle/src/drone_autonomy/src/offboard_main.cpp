#include <memory>

#include <rclcpp/rclcpp.hpp>

#include "drone_autonomy/offboard_node.hpp"

int main(int argc, char** argv) {
  rclcpp::init(argc, argv);
  rclcpp::spin(std::make_shared<drone_autonomy::OffboardNode>());
  rclcpp::shutdown();
  return 0;
}
