-- Runs once, when the postgres volume is empty. Every user owns the schema of its name, so its
-- tables land there and it cannot see the other one.
CREATE USER keycloak WITH PASSWORD 'keycloak';
CREATE SCHEMA keycloak AUTHORIZATION keycloak;

CREATE USER ciba WITH PASSWORD 'ciba';
CREATE SCHEMA ciba AUTHORIZATION ciba;

REVOKE ALL ON SCHEMA public FROM PUBLIC;
