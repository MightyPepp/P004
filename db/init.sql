-- Создали бд (и прописали в docker-compose.yml)

-- Создали таблицы:
-- -- driver
-- driver_license
-- vehicle
-- driving

-- Создать таблицы:
-- violation
-- accident
-- accident_participation
-- accident_scheme

CREATE DATABASE gibdd;

CREATE TABLE IF NOT EXISTS driver ( -- Водитель
    id_driver INT PRIMARY KEY,
    fio VARCHAR(50) NOT NULL,
    birthday DATE NOT NULL,
    address VARCHAR(50),
    phone_number BIGINT
)

-- TODO: настроить проверку в API или где-то ещё не истекла ли дата ВУ
CREATE TABLE IF NOT EXISTS driver_license ( -- Водительское удостоверение
    id_driver_license INT PRIMARY KEY,
    id_driver INT NOT NULL REFERENCES driver(id_driver) ON DELETE CASCADE,
    issue_date DATE NOT NULL,
    validate_period DATE NOT NULL
)

CREATE TABLE vehicle ( -- Транспортное средство
    id_vehicle INT PRIMARY KEY,
    license_plate VARCHAR(50) NOT NULL, -- Госномер
    vin VARCHAR(50) NOT NULL,
    mark VARCHAR(50) NOT NULL,
    model VARCHAR(50),
    year_of_manufacture INT, -- Просто год в виде числа типа 2002
    color VARCHAR(25)
)

CREATE TABLE driving ( -- Управление транспортным средством (таблица связи)
    id_driver INT NOT NULL REFERENCES driver(id_driver) ON DELETE CASCADE,
    id_vehicle INT NOT NULL REFERENCES vehicle(id_vehicle) ON DELETE CASCADE,
    PRIMARY KEY (id_driver, id_vehicle)
)

CREATE TABLE traffic_violation ( -- Нарушение ПДД
    id_violation INT PRIMARY KEY,
    id_driver INT NOT NULL REFERENCES driver(id_driver) ON DELETE CASCADE,
    violation_date DATE NOT NULL,
    violation_time TIME,
    violation_location VARCHAR(50),
    violation_type VARCHAR(50)
)

CREATE TABLE traffic_accident ( -- ДТП
    id_accident INT PRIMARY KEY,
    accident_date DATE NOT NULL,
    accident_time TIME,
    accident_location VARCHAR(50),
    accident_description VARCHAR(200)
)

CREATE TABLE accident_diagram ( -- Схема ДТП
    id_diagram INT PRIMARY KEY,
    id_accident INT REFERENCES traffic_accident(id_accident) ON DELETE CASCADE,
    diagram_description VARCHAR(200)
)

CREATE TABLE accident_involvement ( -- Участие в ДТП
    id_involvement INT PRIMARY KEY,
    id_accident INT REFERENCES traffic_accident(id_accident) ON DELETE CASCADE,
    id_driver INT REFERENCES driver(id_driver) ON DELETE CASCADE,
    id_vehicle INT REFERENCES vehicle(id_vehicle) ON DELETE CASCADE,
    damage_degree VARCHAR(100),
    culpability VARCHAR(100) -- Виновность
)
