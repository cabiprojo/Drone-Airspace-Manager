#include <gtest/gtest.h>

#include <cmath>

#include "drone_autonomy/frames.hpp"

using drone_autonomy::frames::enu_to_ned;
using drone_autonomy::frames::enu_yaw_to_ned;
using drone_autonomy::frames::ned_to_enu;
using drone_autonomy::frames::ned_yaw_to_enu;
using drone_autonomy::frames::Vec3;

namespace {

constexpr double kPi = 3.14159265358979323846;
constexpr double kTol = 1e-12;

void expect_vec_eq(const Vec3& a, const Vec3& b) {
  EXPECT_NEAR(a.x, b.x, kTol);
  EXPECT_NEAR(a.y, b.y, kTol);
  EXPECT_NEAR(a.z, b.z, kTol);
}

// Angles are equal if they differ by a multiple of 2*pi (so +pi == -pi).
void expect_angle_eq(double a, double b) {
  const double d = std::remainder(a - b, 2.0 * kPi);
  EXPECT_NEAR(d, 0.0, kTol);
}

}  // namespace

TEST(Position, KnownPoint) {
  // 10 m East, 5 m North, 30 m up  ->  5 m North, 10 m East, 30 m up (z = -30 in NED).
  expect_vec_eq(enu_to_ned({10.0, 5.0, 30.0}), {5.0, 10.0, -30.0});
  expect_vec_eq(ned_to_enu({5.0, 10.0, -30.0}), {10.0, 5.0, 30.0});
}

TEST(Position, AxisDirections) {
  expect_vec_eq(enu_to_ned({1.0, 0.0, 0.0}), {0.0, 1.0, 0.0});   // East
  expect_vec_eq(enu_to_ned({0.0, 1.0, 0.0}), {1.0, 0.0, 0.0});   // North
  expect_vec_eq(enu_to_ned({0.0, 0.0, 1.0}), {0.0, 0.0, -1.0});  // Up
}

TEST(Position, AltitudeSignFlips) {
  // Catches a bug that swaps x/y but forgets to negate z.
  EXPECT_LT(enu_to_ned({0.0, 0.0, 30.0}).z, 0.0);
  EXPECT_GT(ned_to_enu({0.0, 0.0, -30.0}).z, 0.0);
}

TEST(Position, RoundTrip) {
  const Vec3 samples[] = {{0, 0, 0}, {1, 2, 3}, {-4.5, 7.25, -0.5}, {1e4, -1e4, 60}};
  for (const Vec3& v : samples) {
    expect_vec_eq(ned_to_enu(enu_to_ned(v)), v);
    expect_vec_eq(enu_to_ned(ned_to_enu(v)), v);
  }
}

TEST(Yaw, CardinalDirections) {
  // Facing East: ENU 0, NED +pi/2.
  expect_angle_eq(enu_yaw_to_ned(0.0), kPi / 2.0);
  // Facing North: ENU +pi/2, NED 0.
  expect_angle_eq(enu_yaw_to_ned(kPi / 2.0), 0.0);
  // Facing West: ENU +pi, NED -pi/2.
  expect_angle_eq(enu_yaw_to_ned(kPi), -kPi / 2.0);
  // Facing South: ENU -pi/2, NED +pi.
  expect_angle_eq(enu_yaw_to_ned(-kPi / 2.0), kPi);
  // And back.
  expect_angle_eq(ned_yaw_to_enu(kPi / 2.0), 0.0);
  expect_angle_eq(ned_yaw_to_enu(0.0), kPi / 2.0);
}

TEST(Yaw, RoundTrip) {
  for (double y = -kPi; y <= kPi; y += 0.1) {
    expect_angle_eq(ned_yaw_to_enu(enu_yaw_to_ned(y)), y);
    expect_angle_eq(enu_yaw_to_ned(ned_yaw_to_enu(y)), y);
  }
}

TEST(Yaw, ResultIsWrapped) {
  // pi/2 - (-pi) = 3pi/2 unwrapped; must come back inside [-pi, pi].
  const double out = enu_yaw_to_ned(-kPi);
  EXPECT_GE(out, -kPi);
  EXPECT_LE(out, kPi);
  expect_angle_eq(out, -kPi / 2.0);

  // Inputs outside [-pi, pi] are also accepted and wrapped.
  const double big = enu_yaw_to_ned(7.0 * kPi);
  EXPECT_GE(big, -kPi);
  EXPECT_LE(big, kPi);
}
