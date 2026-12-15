--liquibase formatted sql

--changeset ciba:002-index-user-event-realm-name-time
--preconditions onFail:MARK_RAN
--precondition-sql-check expectedResult:0 SELECT count(*) FROM pg_indexes WHERE schemaname = 'events' AND indexname = 'user_event_realm_name_time'
CREATE INDEX user_event_realm_name_time ON user_event (realm_name, time);
--rollback DROP INDEX user_event_realm_name_time;
