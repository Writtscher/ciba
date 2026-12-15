--liquibase formatted sql

--changeset ciba:002-index-user-event-realm-name-time
CREATE INDEX user_event_realm_name_time ON user_event (realm_name, time);
--rollback DROP INDEX user_event_realm_name_time;
