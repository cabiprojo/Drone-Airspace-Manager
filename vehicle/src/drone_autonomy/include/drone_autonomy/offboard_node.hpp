#pragma once

#include <px4_msgs/msg/offboard_control_mode.hpp> // tells PX4 kind of setpoint is coming (position, velo, etc)
#include <px4_msgs/msg/trajectory_setpoint.hpp> // carries target position and yaw

#include <rclcpp/rclcpp.hpp>

#include "drone_autonomy/frames.hpp"

namespace drone_autonomy {

class OffboardNode : public rclcpp::Node {
    public:
        OffboardNode();

        // where drone should be, in fleet frame (ENU, meters) and yaw (ENU, rad)
        // the state machine will call this later. the stream just repeats the latest value
        void set_target(const frames::Vec3& enu_position, double enu_yaw);

    private:
        // setpoint is target value you give controller to aim for
        void publish_setpoint(); // called by the timer every period

        rclcpp::Publisher<px4_msgs::msg::OffboardControlMode>::SharedPtr mode_pub_;
        rclcpp::Publisher<px4_msgs::msg::TrajectorySetpoint>::SharedPtr setpoint_pub_;
        rclcpp::TimerBase::SharedPtr timer_;

        frames::Vec3 target_enu_;
        double target_yaw_enu_{0.0};
};

} // namespace drone_autonomy