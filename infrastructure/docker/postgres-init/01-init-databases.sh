#!/bin/bash
set -euo pipefail

psql -v ON_ERROR_STOP=1 --username "$POSTGRES_USER" --dbname "$POSTGRES_DB" <<-EOSQL
    CREATE USER identity_user WITH PASSWORD 'identity_pass';
    CREATE DATABASE identity_db OWNER identity_user;

    CREATE USER passenger_user WITH PASSWORD 'passenger_pass';
    CREATE DATABASE passenger_db OWNER passenger_user;

    CREATE USER driver_user WITH PASSWORD 'driver_pass';
    CREATE DATABASE driver_db OWNER driver_user;

    CREATE USER ride_user WITH PASSWORD 'ride_pass';
    CREATE DATABASE ride_db OWNER ride_user;

    CREATE USER dispatch_user WITH PASSWORD 'dispatch_pass';
    CREATE DATABASE dispatch_db OWNER dispatch_user;

    CREATE USER location_user WITH PASSWORD 'location_pass';
    CREATE DATABASE location_db OWNER location_user;

    CREATE USER pricing_user WITH PASSWORD 'pricing_pass';
    CREATE DATABASE pricing_db OWNER pricing_user;

    CREATE USER payment_user WITH PASSWORD 'payment_pass';
    CREATE DATABASE payment_db OWNER payment_user;

    CREATE USER notification_user WITH PASSWORD 'notification_pass';
    CREATE DATABASE notification_db OWNER notification_user;

    CREATE USER operations_user WITH PASSWORD 'operations_pass';
    CREATE DATABASE operations_db OWNER operations_user;
EOSQL

for db in identity_db passenger_db driver_db ride_db dispatch_db location_db pricing_db payment_db notification_db operations_db; do
  psql -v ON_ERROR_STOP=1 --username "$POSTGRES_USER" --dbname "$db" -c "CREATE EXTENSION IF NOT EXISTS pgcrypto;"
done

psql -v ON_ERROR_STOP=0 --username "$POSTGRES_USER" --dbname "location_db" -c "CREATE EXTENSION IF NOT EXISTS postgis;" || true
