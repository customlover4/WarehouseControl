create table users(
    id serial primary key,
    username varchar(255) unique not null,
    password text not null,
    role int not null default 1,
    email varchar(255) not null
);

create table items(
    id serial primary key,
    name varchar(255),
    price int,
    description text
);

CREATE TABLE items_history (
    id SERIAL PRIMARY KEY,
    operation TEXT NOT NULL CHECK (operation IN ('INSERT', 'UPDATE', 'DELETE')),
    item_id INT NOT NULL,
    name VARCHAR(255),
    price INT,
    description TEXT,
    user_id INT REFERENCES users(id) ON DELETE SET NULL,
    changed_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE OR REPLACE FUNCTION log_items_change()
RETURNS TRIGGER AS $$
DECLARE
    v_user_id INT;
BEGIN
    -- Пытаемся прочитать user_id из сессионной переменной
    BEGIN
        v_user_id := current_setting('myapp.user_id', true)::INT;
    EXCEPTION WHEN OTHERS THEN
        v_user_id := NULL; -- если переменная не установлена или не число
    END;

    IF TG_OP = 'INSERT' THEN
        INSERT INTO items_history (operation, item_id, name, price, description, user_id)
        VALUES ('INSERT', NEW.id, NEW.name, NEW.price, NEW.description, v_user_id);
        RETURN NEW;

    ELSIF TG_OP = 'UPDATE' THEN
        INSERT INTO items_history (operation, item_id, name, price, description, user_id)
        VALUES ('UPDATE', OLD.id, OLD.name, OLD.price, OLD.description, v_user_id);
        RETURN NEW;

    ELSIF TG_OP = 'DELETE' THEN
        INSERT INTO items_history (operation, item_id, name, price, description, user_id)
        VALUES ('DELETE', OLD.id, OLD.name, OLD.price, OLD.description, v_user_id);
        RETURN OLD;
    END IF;

    RETURN NULL;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trigger_items_audit
    AFTER INSERT OR UPDATE OR DELETE
    ON items
    FOR EACH ROW
    EXECUTE FUNCTION log_items_change();

    