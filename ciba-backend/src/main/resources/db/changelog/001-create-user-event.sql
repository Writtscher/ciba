--liquibase formatted sql

--changeset ciba:001-create-user-event
--preconditions onFail:MARK_RAN
--precondition-sql-check expectedResult:0 SELECT count(*) FROM information_schema.tables WHERE table_schema = 'events' AND table_name = 'user_event'
CREATE TABLE user_event (
    id          text PRIMARY KEY,
    time        timestamptz,
    type        text NOT NULL,
    realm_id    text,
    realm_name  text,
    client_id   text,
    user_id     text,
    session_id  text,
    ip_address  text,
    error       text,
    details     jsonb,
    received_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX user_event_user_id_time ON user_event (user_id, time);
--rollback DROP TABLE user_event;
