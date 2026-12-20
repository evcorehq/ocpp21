-- The tables of the OCPP 2.1 engine live in their own schema, so the
-- engines of OCPP 1.6, 2.0.1 and 2.1 share one database without clashes.
CREATE SCHEMA IF NOT EXISTS ocpp21;

-- One row per Charging Station: the Charging Station aggregate.
-- identity is the Charging Station identity (Part 4, section 3.1.1). It is
-- case-insensitive, so identity_key holds it in lower case as the key.
-- registration_status is the RegistrationStatusEnumType the CSMS answered
-- to the last BootNotificationRequest; empty before the first one.
CREATE TABLE ocpp21.charging_station (
    identity_key text PRIMARY KEY,
    identity text NOT NULL,
    model text NOT NULL DEFAULT '',
    vendor_name text NOT NULL DEFAULT '',
    serial_number text,
    firmware_version text,
    registration_status text NOT NULL DEFAULT '',
    updated_at timestamptz NOT NULL DEFAULT now(),
    CHECK (identity_key = lower(identity)),
    CHECK (char_length(identity) <= 48)
);
