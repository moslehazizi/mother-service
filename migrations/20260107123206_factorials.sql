-- migrate:up
create table if not exists factorials (
    id bigserial PRIMARY KEY,
    input text NOT NULL,
    "output" text NOT NULL,
    created_at timestamptz default CURRENT_TIMESTAMP,
    updated_at timestamptz default CURRENT_TIMESTAMP,
    deleted_at timestamptz
);

-- migrate:down
DROP TABLE IF EXISTS factorials;
