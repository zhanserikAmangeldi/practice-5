CREATE TABLE job (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    title text not null,
    company text not null,
    salary integer not null,
    created_at timestamp default current_timestamp
);