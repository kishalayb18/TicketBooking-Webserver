

```
CREATE TABLE shows (
    id SERIAL PRIMARY KEY,
    name TEXT NOT NULL,
    available_seats INT NOT NULL
);

ALTER SEQUENCE shows_id_seq RESTART WITH 101;

INSERT INTO shows (name, available_seats) VALUES
('The Lion King', 100),
('Frozen', 120),
('Moana', 90),
('Toy Story 4', 80), 
('Zootopia', 85),
('Finding Nemo', 100), 
('Beauty and the Beast', 70);

SELECT * FROM shows;
```


```
CREATE TABLE bookings (
    id SERIAL PRIMARY KEY,
    show_id INT NOT NULL REFERENCES shows(id),
    user_name TEXT NOT NULL,
    email TEXT NOT NULL,
    seats INT NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

ALTER SEQUENCE bookings_id_seq RESTART WITH 1001;
```
