from google.protobuf.internal import containers as _containers
from google.protobuf.internal import enum_type_wrapper as _enum_type_wrapper
from google.protobuf import descriptor as _descriptor
from google.protobuf import message as _message
from collections.abc import Iterable as _Iterable, Mapping as _Mapping
from typing import ClassVar as _ClassVar, Optional as _Optional, Union as _Union

DESCRIPTOR: _descriptor.FileDescriptor

class Priority(int, metaclass=_enum_type_wrapper.EnumTypeWrapper):
    __slots__ = ()
    PRIORITY_UNSPECIFIED: _ClassVar[Priority]
    ROUTINE: _ClassVar[Priority]
    EMERGENCY: _ClassVar[Priority]

class VehicleMode(int, metaclass=_enum_type_wrapper.EnumTypeWrapper):
    __slots__ = ()
    MODE_UNSPECIFIED: _ClassVar[VehicleMode]
    IDLE: _ClassVar[VehicleMode]
    TAKEOFF: _ClassVar[VehicleMode]
    EN_ROUTE: _ClassVar[VehicleMode]
    HOLD: _ClassVar[VehicleMode]
    APPROACH: _ClassVar[VehicleMode]
    PRECISION_LAND: _ClassVar[VehicleMode]
    LANDED: _ClassVar[VehicleMode]
    RETURN_HOME: _ClassVar[VehicleMode]
    FAILED: _ClassVar[VehicleMode]
PRIORITY_UNSPECIFIED: Priority
ROUTINE: Priority
EMERGENCY: Priority
MODE_UNSPECIFIED: VehicleMode
IDLE: VehicleMode
TAKEOFF: VehicleMode
EN_ROUTE: VehicleMode
HOLD: VehicleMode
APPROACH: VehicleMode
PRECISION_LAND: VehicleMode
LANDED: VehicleMode
RETURN_HOME: VehicleMode
FAILED: VehicleMode

class Vec3(_message.Message):
    __slots__ = ("x", "y", "z")
    X_FIELD_NUMBER: _ClassVar[int]
    Y_FIELD_NUMBER: _ClassVar[int]
    Z_FIELD_NUMBER: _ClassVar[int]
    x: float
    y: float
    z: float
    def __init__(self, x: _Optional[float] = ..., y: _Optional[float] = ..., z: _Optional[float] = ...) -> None: ...

class Waypoint(_message.Message):
    __slots__ = ("position", "eta_s")
    POSITION_FIELD_NUMBER: _ClassVar[int]
    ETA_S_FIELD_NUMBER: _ClassVar[int]
    position: Vec3
    eta_s: float
    def __init__(self, position: _Optional[_Union[Vec3, _Mapping]] = ..., eta_s: _Optional[float] = ...) -> None: ...

class Mission(_message.Message):
    __slots__ = ("mission_id", "priority", "route", "target", "precision_land")
    MISSION_ID_FIELD_NUMBER: _ClassVar[int]
    PRIORITY_FIELD_NUMBER: _ClassVar[int]
    ROUTE_FIELD_NUMBER: _ClassVar[int]
    TARGET_FIELD_NUMBER: _ClassVar[int]
    PRECISION_LAND_FIELD_NUMBER: _ClassVar[int]
    mission_id: str
    priority: Priority
    route: _containers.RepeatedCompositeFieldContainer[Waypoint]
    target: Vec3
    precision_land: bool
    def __init__(self, mission_id: _Optional[str] = ..., priority: _Optional[_Union[Priority, str]] = ..., route: _Optional[_Iterable[_Union[Waypoint, _Mapping]]] = ..., target: _Optional[_Union[Vec3, _Mapping]] = ..., precision_land: _Optional[bool] = ...) -> None: ...

class VehicleState(_message.Message):
    __slots__ = ("vehicle_id", "t_s", "position", "velocity", "battery_frac", "mode", "mission_id", "healthy")
    VEHICLE_ID_FIELD_NUMBER: _ClassVar[int]
    T_S_FIELD_NUMBER: _ClassVar[int]
    POSITION_FIELD_NUMBER: _ClassVar[int]
    VELOCITY_FIELD_NUMBER: _ClassVar[int]
    BATTERY_FRAC_FIELD_NUMBER: _ClassVar[int]
    MODE_FIELD_NUMBER: _ClassVar[int]
    MISSION_ID_FIELD_NUMBER: _ClassVar[int]
    HEALTHY_FIELD_NUMBER: _ClassVar[int]
    vehicle_id: str
    t_s: float
    position: Vec3
    velocity: Vec3
    battery_frac: float
    mode: VehicleMode
    mission_id: str
    healthy: bool
    def __init__(self, vehicle_id: _Optional[str] = ..., t_s: _Optional[float] = ..., position: _Optional[_Union[Vec3, _Mapping]] = ..., velocity: _Optional[_Union[Vec3, _Mapping]] = ..., battery_frac: _Optional[float] = ..., mode: _Optional[_Union[VehicleMode, str]] = ..., mission_id: _Optional[str] = ..., healthy: _Optional[bool] = ...) -> None: ...

class AssignRequest(_message.Message):
    __slots__ = ("vehicle_id", "mission")
    VEHICLE_ID_FIELD_NUMBER: _ClassVar[int]
    MISSION_FIELD_NUMBER: _ClassVar[int]
    vehicle_id: str
    mission: Mission
    def __init__(self, vehicle_id: _Optional[str] = ..., mission: _Optional[_Union[Mission, _Mapping]] = ...) -> None: ...

class HoldRequest(_message.Message):
    __slots__ = ("vehicle_id", "hold_position", "until_s")
    VEHICLE_ID_FIELD_NUMBER: _ClassVar[int]
    HOLD_POSITION_FIELD_NUMBER: _ClassVar[int]
    UNTIL_S_FIELD_NUMBER: _ClassVar[int]
    vehicle_id: str
    hold_position: Vec3
    until_s: float
    def __init__(self, vehicle_id: _Optional[str] = ..., hold_position: _Optional[_Union[Vec3, _Mapping]] = ..., until_s: _Optional[float] = ...) -> None: ...

class RerouteRequest(_message.Message):
    __slots__ = ("vehicle_id", "route")
    VEHICLE_ID_FIELD_NUMBER: _ClassVar[int]
    ROUTE_FIELD_NUMBER: _ClassVar[int]
    vehicle_id: str
    route: _containers.RepeatedCompositeFieldContainer[Waypoint]
    def __init__(self, vehicle_id: _Optional[str] = ..., route: _Optional[_Iterable[_Union[Waypoint, _Mapping]]] = ...) -> None: ...

class Ack(_message.Message):
    __slots__ = ("ok", "reason")
    OK_FIELD_NUMBER: _ClassVar[int]
    REASON_FIELD_NUMBER: _ClassVar[int]
    ok: bool
    reason: str
    def __init__(self, ok: _Optional[bool] = ..., reason: _Optional[str] = ...) -> None: ...

class StreamRequest(_message.Message):
    __slots__ = ()
    def __init__(self) -> None: ...

class Order(_message.Message):
    __slots__ = ("order_id", "priority", "destination", "created_s")
    ORDER_ID_FIELD_NUMBER: _ClassVar[int]
    PRIORITY_FIELD_NUMBER: _ClassVar[int]
    DESTINATION_FIELD_NUMBER: _ClassVar[int]
    CREATED_S_FIELD_NUMBER: _ClassVar[int]
    order_id: str
    priority: Priority
    destination: Vec3
    created_s: float
    def __init__(self, order_id: _Optional[str] = ..., priority: _Optional[_Union[Priority, str]] = ..., destination: _Optional[_Union[Vec3, _Mapping]] = ..., created_s: _Optional[float] = ...) -> None: ...

class FleetEvent(_message.Message):
    __slots__ = ("t_s", "kind", "vehicle_id", "mission_id", "detail")
    T_S_FIELD_NUMBER: _ClassVar[int]
    KIND_FIELD_NUMBER: _ClassVar[int]
    VEHICLE_ID_FIELD_NUMBER: _ClassVar[int]
    MISSION_ID_FIELD_NUMBER: _ClassVar[int]
    DETAIL_FIELD_NUMBER: _ClassVar[int]
    t_s: float
    kind: str
    vehicle_id: str
    mission_id: str
    detail: str
    def __init__(self, t_s: _Optional[float] = ..., kind: _Optional[str] = ..., vehicle_id: _Optional[str] = ..., mission_id: _Optional[str] = ..., detail: _Optional[str] = ...) -> None: ...
