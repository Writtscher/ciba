CREATE SCHEMA ciba;
CREATE TABLE ciba.user_event (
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
CREATE INDEX user_event_user_id_time ON ciba.user_event (user_id, time);
CREATE INDEX user_event_realm_name_time ON ciba.user_event (realm_name, time);
