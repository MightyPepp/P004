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

-- Водитель
CREATE TABLE IF NOT EXISTS driver (
    id_driver INT PRIMARY KEY,
    fio VARCHAR(50) NOT NULL,
    birthday DATE NOT NULL,
    address VARCHAR(50),
    phone_number BIGINT
);

-- Водительское удостоверение
-- TODO: настроить проверку в API или где-то ещё не истекла ли дата ВУ
CREATE TABLE IF NOT EXISTS driver_license (
    id_driver_license INT PRIMARY KEY,
    id_driver INT NOT NULL REFERENCES driver(id_driver) ON DELETE CASCADE,
    issue_date DATE NOT NULL,
    validate_period DATE NOT NULL
);

-- Транспортное средство
CREATE TABLE vehicle (
    id_vehicle INT PRIMARY KEY,
    license_plate VARCHAR(50) NOT NULL, -- Госномер
    vin VARCHAR(50) NOT NULL,
    mark VARCHAR(50) NOT NULL,
    model VARCHAR(50),
    year_of_manufacture INT, -- Просто год в виде числа типа 2002
    color VARCHAR(25)
);

-- Управление транспортным средством (таблица связи)
CREATE TABLE driving (
    id_driver INT NOT NULL REFERENCES driver(id_driver) ON DELETE CASCADE,
    id_vehicle INT NOT NULL REFERENCES vehicle(id_vehicle) ON DELETE CASCADE,
    PRIMARY KEY (id_driver, id_vehicle)
);

-- CREATE TABLE traffic_violation (
--
-- )
