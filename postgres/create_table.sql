-- create shows table
CREATE TABLE IF NOT EXISTS shows (
id SERIAL PRIMARY KEY,
name TEXT NOT NULL,
show_time TIMESTAMP NOT NULL,
available_seats INT NOT NULL,
price_regular INT NOT NULL,
price_premium INT NOT NULL,
price_vip INT NOT NULL
); 

-- start sequence at 101
ALTER SEQUENCE shows_id_seq RESTART WITH 101;


-- bookings
CREATE TABLE IF NOT EXISTS bookings (
id SERIAL PRIMARY KEY,
show_id INT REFERENCES shows(id),
ticket_number TEXT UNIQUE NOT NULL,
user_email TEXT NOT NULL,
seat_type TEXT NOT NULL,
seats_booked INT NOT NULL,
price_each INT NOT NULL,
total_price INT NOT NULL,
status TEXT NOT NULL,
booked_at TIMESTAMP DEFAULT NOW()
);


-- payments
CREATE TABLE IF NOT EXISTS payments (
id SERIAL PRIMARY KEY,
booking_id INT REFERENCES bookings(id),
payment_id TEXT,
amount INT,
status TEXT,
created_at TIMESTAMP DEFAULT NOW()
);
