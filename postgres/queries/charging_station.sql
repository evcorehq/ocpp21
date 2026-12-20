-- name: ChargingStation :one
-- ChargingStation returns one Charging Station by its identity, in any case.
SELECT identity, model, vendor_name, serial_number, firmware_version,
    registration_status
FROM ocpp21_charging_station
WHERE identity_key = lower(sqlc.arg(identity)::text);

-- name: SaveChargingStation :exec
-- SaveChargingStation inserts a Charging Station, or replaces the one with
-- the same identity.
INSERT INTO ocpp21_charging_station (
    identity_key, identity, model, vendor_name, serial_number,
    firmware_version, registration_status
) VALUES (
    lower(sqlc.arg(identity)::text), sqlc.arg(identity), sqlc.arg(model),
    sqlc.arg(vendor_name), sqlc.narg(serial_number),
    sqlc.narg(firmware_version), sqlc.arg(registration_status)
)
ON CONFLICT (identity_key) DO UPDATE SET
    identity = EXCLUDED.identity,
    model = EXCLUDED.model,
    vendor_name = EXCLUDED.vendor_name,
    serial_number = EXCLUDED.serial_number,
    firmware_version = EXCLUDED.firmware_version,
    registration_status = EXCLUDED.registration_status,
    updated_at = now();
