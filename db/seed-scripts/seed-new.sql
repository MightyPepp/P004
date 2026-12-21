DROP TABLE IF EXISTS accident_involvement CASCADE;
DROP TABLE IF EXISTS accident_diagram CASCADE;
DROP TABLE IF EXISTS traffic_accident CASCADE;
DROP TABLE IF EXISTS traffic_violation CASCADE;
DROP TABLE IF EXISTS driving CASCADE;
DROP TABLE IF EXISTS driver_license CASCADE;
DROP TABLE IF EXISTS vehicle CASCADE;
DROP TABLE IF EXISTS driver CASCADE;

CREATE TABLE driver (
    id_driver serial PRIMARY KEY,
    fio varchar(150) NOT NULL,
    birthday date NOT NULL CHECK (birthday <= current_date),
    address varchar(200) NOT NULL,
    phone_number varchar(20) NOT NULL UNIQUE
);

CREATE TABLE driver_license (
    id_driver_license serial PRIMARY KEY,
    id_driver int NOT NULL REFERENCES driver(id_driver) ON DELETE RESTRICT,
    issue_date date NOT NULL CHECK (issue_date <= current_date),
    expiration_date date NOT NULL,
    category varchar(20) NOT NULL,
    CHECK (expiration_date > issue_date)
);

CREATE TABLE vehicle (
    id_vehicle serial PRIMARY KEY,
    license_plate varchar(15) NOT NULL UNIQUE,
    vin varchar(17) NOT NULL UNIQUE,
    mark varchar(50) NOT NULL,
    model varchar(50) NOT NULL,
    year_of_manufacture int NOT NULL CHECK (year_of_manufacture >= 1886 AND year_of_manufacture <= extract(year from current_date)),
    color varchar(30)
);

CREATE TABLE driving (
    id_vehicle int NOT NULL REFERENCES vehicle(id_vehicle) ON DELETE CASCADE,
    id_driver int NOT NULL REFERENCES driver(id_driver) ON DELETE CASCADE,
    PRIMARY KEY (id_vehicle, id_driver)
);

CREATE TABLE traffic_violation (
    id_violation serial PRIMARY KEY,
    id_driver int NOT NULL REFERENCES driver(id_driver) ON DELETE RESTRICT,
    id_vehicle int NOT NULL REFERENCES vehicle(id_vehicle) ON DELETE RESTRICT,
    violation_date date NOT NULL CHECK (violation_date <= current_date),
    violation_time time NOT NULL,
    violation_location varchar(200) NOT NULL,
    violation_type varchar(100) NOT NULL,
    fine_amount numeric(10,2) NOT NULL CHECK (fine_amount > 0),
    CHECK (violation_type IN ('Превышение скорости', 'Проезд на запрещающий сигнал',
    'Непристёгнутый ремень', 'Неправильная парковка', 'Управление в нетрезвом виде',
    'Отсутствие страховки'))
);

CREATE TABLE traffic_accident (
    id_accident serial PRIMARY KEY,
    accident_date date NOT NULL CHECK (accident_date <= current_date),
    accident_time time NOT NULL,
    accident_location varchar(200) NOT NULL,
    accident_description text
);

CREATE TABLE accident_diagram (
    id_diagram serial PRIMARY KEY,
    id_accident int NOT NULL UNIQUE REFERENCES traffic_accident(id_accident) ON DELETE CASCADE,
    accident_description text NOT NULL
);

CREATE TABLE accident_involvement (
    id_involvement serial PRIMARY KEY,
    id_accident int NOT NULL REFERENCES traffic_accident(id_accident) ON DELETE CASCADE,
    id_driver int NOT NULL REFERENCES driver(id_driver) ON DELETE RESTRICT,
    id_vehicle int NOT NULL REFERENCES vehicle(id_vehicle) ON DELETE RESTRICT,
    damage_degree varchar(100),
    culpability boolean NOT NULL
);


INSERT INTO driver (fio, birthday, address, phone_number)
SELECT
    'Водитель ' || gs || ' ' || (ARRAY['Иванов','Петров','Сидоров','Кузнецов','Смирнов','Волков','Морозов','Новиков','Фёдоров','Соколов'])[1 + (gs % 10)] || ' ' ||
        (ARRAY['Иванович','Петрович','Сергеевич','Алексеевич','Дмитриевич','Михайлович','Андреевич','Николаевич','Владимирович','Олегович'])[1 + (gs % 10)],
    (DATE '1970-01-01' + ((gs * 37) % 12000))::date,
    'г. Москва, ул. ' || (ARRAY['Ленина','Тверская','Пушкина','Гагарина','Садовая','Парковая','Лесная','Речная','Полевая','Центральная'])[1 + (gs % 10)] || ', д. ' || (1 + (gs % 100)),
    '79' || LPAD(gs::text, 9, '0')
FROM generate_series(1, 60) AS gs;

INSERT INTO vehicle (license_plate, vin, mark, model, year_of_manufacture, color)
SELECT
    LPAD((gs % 200)::text, 3, '0') || (ARRAY['А','В','Е','К','М','Н','О','Р','С','Т'])[1 + (gs % 10)] || (ARRAY['А','В','Е','К','М','Н','О','Р','С','Т'])[1 + ((gs + 3) % 10)] || (gs % 100)::text || '77',
    'XTA' || LPAD(gs::text, 14, '0'),
    (ARRAY['Toyota','BMW','Mercedes','Audi','Volkswagen','Lada','Kia','Hyundai','Ford','Renault'])[1 + (gs % 10)],
    (ARRAY['Camry','X5','E200','A6','Polo','Vesta','Rio','Solaris','Focus','Logan'])[1 + (gs % 10)],
    2000 + (gs % 25),
    (ARRAY['Белый','Чёрный','Серый','Синий','Красный','Зелёный','Жёлтый','Оранжевый','Коричневый','Бежевый'])[1 + (gs % 10)]
FROM generate_series(1, 60) AS gs;

INSERT INTO driver_license (id_driver, issue_date, expiration_date, category)
SELECT
    d.id_driver,
    GREATEST(
        (d.birthday + INTERVAL '18 years')::date,
        (DATE '2018-01-01' + ((d.id_driver * 13 + k) % 2500))
    ) AS issue_date,
    GREATEST(
        (d.birthday + INTERVAL '18 years')::date,
        (DATE '2018-01-01' + ((d.id_driver * 13 + k) % 2500))
    ) + INTERVAL '10 years' AS expiration_date,
    (ARRAY['B','C','D','BE','CE','DE','A','M'])[1 + ((d.id_driver + k) % 8)]
FROM driver d
JOIN generate_series(0, 1) AS k ON true
WHERE d.id_driver <= 40
ORDER BY d.id_driver, k;

INSERT INTO driver_license (id_driver, issue_date, expiration_date, category)
SELECT
    d.id_driver,
    GREATEST((d.birthday + INTERVAL '18 years')::date, DATE '2020-01-01' + (d.id_driver % 500)),
    GREATEST((d.birthday + INTERVAL '18 years')::date, DATE '2020-01-01' + (d.id_driver % 500)) + INTERVAL '10 years',
    (ARRAY['B','C','D','BE','CE','DE','A','M'])[1 + (d.id_driver % 8)]
FROM driver d
WHERE d.id_driver BETWEEN 41 AND 60;

INSERT INTO driving (id_vehicle, id_driver)
SELECT DISTINCT
    v.id_vehicle,
    d.id_driver
FROM vehicle v
JOIN driver d ON ((v.id_vehicle * 7 + d.id_driver * 13) % 60) = (v.id_vehicle % 30)
WHERE v.id_vehicle <= 60 AND d.id_driver <= 60
ORDER BY v.id_vehicle, d.id_driver
LIMIT 90;

INSERT INTO traffic_violation (id_driver, id_vehicle, violation_date, violation_time, violation_location, violation_type, fine_amount)
SELECT
    1 + ((gs * 7) % 60) AS id_driver,
    1 + ((gs * 11) % 60) AS id_vehicle,
    (DATE '2024-01-01' + ((gs * 17) % 700))::date,
    (TIME '00:00' + ((gs * 37) % 86400) * INTERVAL '1 second')::time,
    'г. Москва, ул. ' || (ARRAY['Ленина','Тверская','Пушкина','Гагарина','Садовая','Парковая','Лесная','Речная','Полевая','Центральная'])[1 + (gs % 10)] || ', д. ' || (1 + (gs % 150)),
    (ARRAY['Превышение скорости','Проезд на запрещающий сигнал','Непристёгнутый ремень','Неправильная парковка','Управление в нетрезвом виде','Отсутствие страховки'])[1 + (gs % 6)],
    (ARRAY[500, 1000, 1500, 2000, 3000, 5000, 10000, 15000, 30000])[1 + (gs % 9)]::numeric(10,2)
FROM generate_series(1, 80) AS gs;

INSERT INTO traffic_accident (accident_date, accident_time, accident_location, accident_description)
SELECT
    (DATE '2024-01-01' + ((gs * 19) % 700))::date,
    (TIME '00:00' + ((gs * 41) % 86400) * INTERVAL '1 second')::time,
    'г. Москва, ' || (ARRAY['Ленинский пр-т','Кутузовский пр-т','ул. Тверская','ул. Арбат','ул. Покровка','ш. Энтузиастов','ул. Профсоюзная','ул. Мичуринский пр-т'])[1 + (gs % 8)] || ', д. ' || (1 + (gs % 120)),
    'ДТП №' || gs || ': ' || (ARRAY['столкновение двух ТС','наезд на пешехода','опрокидывание','столкновение с препятствием','цепное ДТП'])[1 + (gs % 5)]
FROM generate_series(1, 60) AS gs;

INSERT INTO accident_diagram (id_accident, accident_description)
SELECT
    a.id_accident,
    'Схема ДТП №' || a.id_accident || ': ' || (ARRAY['ТС расположены вдоль проезжей части','ТС столкнулись на перекрёстке','ТС перевернулось на обочине','ТС врезалось в ограждение','ТС столкнулись на встречной полосе'])[1 + (a.id_accident % 5)]
FROM traffic_accident a;

INSERT INTO accident_involvement (id_accident, id_driver, id_vehicle, damage_degree, culpability)
SELECT
    1 + ((gs * 7) % 60) AS id_accident,
    1 + ((gs * 13) % 60) AS id_driver,
    1 + ((gs * 17) % 60) AS id_vehicle,
    (ARRAY['Без повреждений','Незначительные','Средние','Сильные','Критические'])[1 + (gs % 5)],
    (gs % 3 = 0) AS culpability
FROM generate_series(1, 90) AS gs;
