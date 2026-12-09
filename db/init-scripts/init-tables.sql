-- Таблица Водитель
create table driver (
    id_driver serial primary key,
    fio varchar(150) not null,
    birthday date not null check (birthday <= current_date),
    address varchar(200) not null,
    phone_number varchar(20) not null unique
);

-- Таблица Водительское_удостоверение
create table driver_license (
    id_driver_license serial primary key,
    id_driver int not null references driver(id_driver) on delete restrict,
    issue_date date not null check (issue_date <= current_date),
    expiration_date date not null,
    category varchar(20) not null,
    check (expiration_date > issue_date)
);

-- Таблица Транспортное_средство
create table vehicle (
    id_vehicle serial primary key,
    license_plate varchar(15) not null unique,
    vin varchar(17) not null unique,
    mark varchar(50) not null,
    model varchar(50) not null,
    year_of_manufacture int not null check (year_of_manufacture >= 1886 and year_of_manufacture <=
    extract(year from current_date)),
    color varchar(30)
);

-- Таблица Управление_ТС (связь многие-ко-многим)
create table driving (
    id_vehicle int not null references vehicle(id_vehicle) on delete cascade,
    id_driver int not null references driver(id_driver) on delete cascade,
    primary key (id_vehicle, id_driver)
);

-- Таблица Нарушение_ПДД
create table traffic_violation (
    id_violation serial primary key,
    id_driver int not null references driver(id_driver) on delete restrict,
    id_vehicle int not null references vehicle(id_vehicle) on delete restrict,
    violation_date date not null check (violation_date <= current_date),
    violation_time time not null,
    violation_location varchar(200) not null,
    violation_type varchar(100) not null,
    check (violation_type in ('Превышение скорости', 'Проезд на запрещающий сигнал',
    'Непристёгнутый ремень', 'Неправильная парковка', 'Управление в нетрезвом виде',
    'Отсутствие страховки'))
);

-- Таблица ДТП
create table traffic_accident (
    id_accident serial primary key,
    accident_date date not null check (accident_date <= current_date),
    accident_time time not null,
    accident_location varchar(200) not null,
    accident_description text
);

-- Таблица Схема_ДТП (1:1 с ДТП)
create table accident_diagram (
    id_diagram serial primary key,
    id_accident int not null unique references traffic_accident(id_accident) on delete cascade,
    accident_description text not null
);

-- Таблица Участие_в_ДТП (связь многие-ко-многим между ДТП, водителями и ТС)
create table accident_involvement (
    id_involvement serial primary key,
    id_accident int not null references traffic_accident(id_accident) on delete cascade,
    id_driver int not null references driver(id_driver) on delete restrict,
    id_vehicle int not null references vehicle(id_vehicle) on delete restrict,
    damage_degree varchar(100),
    culpability boolean not null
);
