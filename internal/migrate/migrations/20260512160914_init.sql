-- +goose Up
CREATE TABLE department (
    id         SERIAL PRIMARY KEY,
    name       VARCHAR(200) NOT NULL CHECK (name <> ''),
    parent_id  INTEGER REFERENCES department(id) ON DELETE CASCADE,
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX uq_department_parent_name
    ON department (COALESCE(parent_id, 0), name);

CREATE TABLE employee (
    id            SERIAL PRIMARY KEY,
    department_id INTEGER NOT NULL REFERENCES department(id) ON DELETE CASCADE,
    full_name     VARCHAR(200) NOT NULL CHECK (full_name <> ''),
    position      VARCHAR(200) NOT NULL CHECK (position <> ''),
    hired_at      DATE,
    created_at    TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_department_parent_id   ON department(parent_id);
CREATE INDEX idx_employee_department_id ON employee(department_id);

-- +goose Down
DROP TABLE IF EXISTS employee;
DROP TABLE IF EXISTS department;
