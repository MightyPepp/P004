-- Таблица Водитель
CREATE TABLE driver (
    id_driver SERIAL PRIMARY KEY,
    fio VARCHAR(150) NOT NULL,
    birthday DATE NOT NULL CHECK (birthday <= CURRENT_DATE),
    address VARCHAR(200) NOT NULL,
    phone_number VARCHAR(20) NOT NULL UNIQUE
);

-- Таблица Водительское_удостоверение
CREATE TABLE driver_license (
    id_driver_license SERIAL PRIMARY KEY,
    id_driver INT NOT NULL REFERENCES driver(id_driver) ON DELETE RESTRICT,
    issue_data DATE NOT NULL CHECK (issue_data <= CURRENT_DATE),
    expiration_date DATE NOT NULL,
    category VARCHAR(20) NOT NULL,
    CHECK (expiration_date > issue_data)
);

-- Таблица Транспортное_средство
CREATE TABLE vehicle (
    id_vehicle SERIAL PRIMARY KEY,
    license_plate VARCHAR(15) NOT NULL UNIQUE,
    vin VARCHAR(17) NOT NULL UNIQUE,
    mark VARCHAR(50) NOT NULL,
    model VARCHAR(50) NOT NULL,
    year_of_manufacture INT NOT NULL CHECK (year_of_manufacture >= 1886 AND year_of_manufacture <=
    EXTRACT(YEAR FROM CURRENT_DATE)),
    color VARCHAR(30)
);

-- Таблица Управление_ТС (связь многие-ко-многим)
CREATE TABLE driving (
    id_vehicle INT NOT NULL REFERENCES vehicle(id_vehicle) ON DELETE CASCADE,
    id_driver INT NOT NULL REFERENCES driver(id_driver) ON DELETE CASCADE,
    PRIMARY KEY (id_vehicle, id_driver)
);

-- Таблица Нарушение_ПДД
CREATE TABLE traffic_violation (
    id_violation SERIAL PRIMARY KEY,
    id_driver INT NOT NULL REFERENCES driver(id_driver) ON DELETE RESTRICT,
    id_vehicle INT NOT NULL REFERENCES vehicle(id_vehicle) ON DELETE RESTRICT,
    violation_date DATE NOT NULL CHECK (violation_date <= CURRENT_DATE),
    violation_time TIME NOT NULL,
    violation_location VARCHAR(200) NOT NULL,
    violation_type VARCHAR(100) NOT NULL,
    CHECK (violation_type IN ('Превышение скорости', 'Проезд на запрещающий сигнал',
    'Непристёгнутый ремень', 'Неправильная парковка', 'Управление в нетрезвом виде',
    'Отсутствие страховки'))
);

-- Таблица ДТП
CREATE TABLE traffic_accident (
    id_accident SERIAL PRIMARY KEY,
    accident_date DATE NOT NULL CHECK (accident_date <= CURRENT_DATE),
    accident_time TIME NOT NULL,
    accident_location VARCHAR(200) NOT NULL,
    accident_description TEXT
);

-- Таблица Схема_ДТП (1:1 с ДТП)
CREATE TABLE accident_diagram (
    id_diagram SERIAL PRIMARY KEY,
    id_accident INT NOT NULL UNIQUE REFERENCES traffic_accident(id_accident) ON DELETE CASCADE,
    accident_description TEXT NOT NULL
);

-- Таблица Участие_в_ДТП (связь многие-ко-многим между ДТП, водителями и ТС)
CREATE TABLE accident_involvement (
    id_involvement SERIAL PRIMARY KEY,
    id_accident INT NOT NULL REFERENCES traffic_accident(id_accident) ON DELETE CASCADE,
    id_driver INT NOT NULL REFERENCES driver(id_driver) ON DELETE RESTRICT,
    id_vehicle INT NOT NULL REFERENCES vehicle(id_vehicle) ON DELETE RESTRICT,
    damage_degree VARCHAR(100),
    culpability BOOLEAN NOT NULL
);
