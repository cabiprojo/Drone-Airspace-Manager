#pragma once

namespace drone_autonomy::frames {

struct Vec3 {
    double x{0.0};
    double y{0.0};
    double z{0.0};
};

// 'Yaw' is the drone's angle it is facing when viewed from above
// fleet layer (ENU): x = East, y = North, z = Up
//      Yaw: 0 = East, counter-clockwise (CCW) positive
// PX4 (NED): x = North, y = East, z = Down
//      Yaw: 0 = North, clockwise (CW) positive

// positions, velocities and accelerations all convert the same way
Vec3 enu_to_ned(const Vec3& enu);
Vec3 ned_to_enu(const Vec3& ned);

// Yaw in radians, result wrapped to [-pi, pi]
double enu_yaw_to_ned(double yaw_enu);
double ned_yaw_to_enu(double yaw_ned);

} // namespace drone_autonomy::frames
