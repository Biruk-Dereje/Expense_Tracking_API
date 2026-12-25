create table if not EXISTS todo (
  id serial primary key,
  name varchar(255) not null,
  status varchar(255) not null,
  is_deleted boolean not null default false
);