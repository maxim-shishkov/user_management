begin;

create table users (
    id uuid not null primary key,
    name text not null,
    email text not null,
    created_at timestamp with time zone not null,
    updated_at timestamp with time zone not null
);

commit;