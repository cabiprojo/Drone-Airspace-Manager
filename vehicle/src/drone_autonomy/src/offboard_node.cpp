#include "drone_autonomy/offboard_node.hpp"

#include <chrono>
#include <limits>

namespace drone_autonomy {

namespace {
constexpr float kNaN = std::numeric_limits<float>::quiet_NaN();
}

OffboardNode::OffboardNode() : Node("offboard") {
    // all tunables are ROS parameters
    const double rate_hz = declare_parameter("setpoint_rate_hz", 20.0);
    target_enu_.x = declare_parameter("initial_target_x", 0.0);
    target_enu_.y = declare_parameter("initial_target_y", 0.0);
    target_enu_.z = declare_parameter("initial_target_z", 0.0);

    // PX4 DDS (data distribution service) bridge lets ROS 2 programs talk to PX4
    // Best-effort: a lost setpoint is replaced by the next one
    // (Subscribers on PX4's /fmu/out topics must also be best-effort
    // reliable means resent lost messages (this bridge is not reliable)
    const auto qos = rclcpp::QoS(rclcpp::KeepLast(1)).best_effort();
    mode_pub_ = create_publisher<px4_msgs::msg::OffboardControlMode>("/fmu/in/offboard_control_mode", qos);
    setpoint_pub_ = create_publisher<px4_msgs::msg::TrajectorySetpoint>("/fmu/in/trajectory_setpoint", qos);
    timer_ = create_wall_timer(std::chrono::duration<double>(1.0 / rate_hz), [this] { publish_setpoint(); });
}

void OffboardNode::set_target(const frames::Vec3& enu_position, double enu_yaw) {
    target_enu_ = enu_position;
    target_yaw_enu_ = enu_yaw;
}

void OffboardNode::publish_setpoint() {
  const uint64_t now_us = get_clock()->now().nanoseconds() / 1000;

  px4_msgs::msg::OffboardControlMode mode{};
  mode.timestamp = now_us;
  mode.position = true;  // we command position only
  mode.velocity = false;
  mode.acceleration = false;
  mode.attitude = false;
  mode.body_rate = false;
  mode_pub_->publish(mode);

  // ENU -> NED happens here, at the PX4 boundary, and nowhere else
  const frames::Vec3 ned = frames::enu_to_ned(target_enu_);

  px4_msgs::msg::TrajectorySetpoint sp{};
  sp.timestamp = now_us;
  sp.position = {static_cast<float>(ned.x), static_cast<float>(ned.y),
                 static_cast<float>(ned.z)};
  sp.velocity = {kNaN, kNaN, kNaN};  // NaN means "not controlled"
  sp.acceleration = {kNaN, kNaN, kNaN};
  sp.yaw = static_cast<float>(frames::enu_yaw_to_ned(target_yaw_enu_));
  setpoint_pub_->publish(sp);
}

} // namespace drone_autonomy


