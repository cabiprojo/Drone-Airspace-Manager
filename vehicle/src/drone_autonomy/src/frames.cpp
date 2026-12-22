#include "drone_autonomy/frames.hpp"

#include <cmath>

namespace drone_autonomy::frames {


namespace {
constexpr double kPi = 3.14159265358979323846;

double wrap_pi(double a) {
  // fmod keeps the sign of the input, so shift into [0, 2pi) first.
  a = std::fmod(a + kPi, 2.0 * kPi);
  if (a < 0.0) a += 2.0 * kPi;
  return a - kPi;
}
} // namespace

// Swap x and y, negate z
// This mapping is its own inverse, so both directions use same arithmetic
Vec3 enu_to_ned(const Vec3& enu) { return {enu.y, enu.x, -enu.z}; }
Vec3 ned_to_enu(const Vec3& ned) { return {ned.y, ned.x, -ned.z}; }

// ENU yaw is measured CCW from East
// NED yaw is measured CW from North
// a heading of East is 0 in ENU and +pi/2 in NED. 
// turning CCW in one frame is turning CW in the other, hence sign flip. also self-inverse
double enu_yaw_to_ned(double yaw_enu) { return wrap_pi(kPi / 2.0 - yaw_enu); }
double ned_yaw_to_enu(double yaw_ned) { return wrap_pi(kPi / 2.0 - yaw_ned); }

} // namespace drone_autonomy::frames