# Выбранные ограничения

1. Возраст водителя на момент выдачи водительского удостоверения
должен быть не менее 18 лет.
2. Один водитель может иметь несколько водительских удостоверений
разных категорий.
3. Один водитель не может иметь два действующих удостоверения одной
и той же категории.
4. VIN номер транспортного средства должен быть уникальным.
5. Номер телефона водителя должен быть уникальным.
6. Дата выдачи удостоверения должна быть меньше даты окончания его
действия.
7. Срок действия удостоверения не может быть отрицательным.
8. Государственный регистрационный номер должен быть уникальным.
9. Год выпуска транспортного средства не может быть меньше 1886 года.
10. Каждое нарушение ПДД должно быть связано с конкретным
водителем.
11. Дата нарушения не может быть больше текущей даты.
12. Каждое нарушение ПДД должно быть связано с конкретным
транспортным средством.
13. Сумма штрафа должна быть больше нуля.
14. Дата ДТП не может быть больше текущей даты.
15. Каждое ДТП должно быть связано хотя бы с одним транспортным
средством.
16. Каждое ДТП должно быть связано хотя бы с одним водителем.
17. Тип нарушения принимает только заранее заданные значение.

# Реализация ограничений

## 1. Возраст водителя

Реализовано триггером. Триггерная функция работает так:
```SQL
-- Вот последний вроде правильный но не срабатывающий вариант функции
create or replace function check_driver_age_func()
returns trigger as $$
declare
	_birthday date := (
		select birthday from driver where id_driver = new.id_driver
	);
	driver_age int;
begin
	driver_age := extract(year from age(new.issue_date, _birthday));
	if driver_age < 18 then
		raise exception 'Водителю нет 18 лет';
	end if;
	return new;
end;
$$ language plpgsql;
```
Сам триггер объявлен так:
```SQL
-- Вот код создания триггера
create trigger check_driver_age_trigger
before insert
on driver_license
for each row -- Сколько ж часов я искал ошибку...
execute function check_driver_age_func();
```

## 2. Несколько ВУ у водителя

Так как поле `id_driver` в таблице `driver_license` не уникально, ограничение соблюдено на уровне кода оператора создания таблицы `driver_license`:
```SQL
-- Таблица Водительское_удостоверение
create table driver_license (
    id_driver_license serial primary key,
    id_driver int not null references driver(id_driver) on delete restrict,
    issue_date date not null check (issue_date <= current_date),
    expiration_date date not null,
    category varchar(20) not null,
    check (expiration_date > issue_date)
);
```

## 3. Дубликаты действующих ВУ у водителя по категории

Данное ограничение реализовано триггером, проверяющим при вставке новой записи в таблицу `driver_license`, есть ли у водителя действующее ВУ той же категории. Триггерная функция выглядит так:
```SQL
-- Триггерная функция, работающая на основе
-- функции, которая проверяет, есть ли в базе действующее
-- ВУ такой же категории
create or replace function deny_equal_category()
returns trigger as $$
begin 
	if check_equal_category_func(new.id_driver, new.category) then
		raise exception 'У водителя не может быть два действующих удостоверения одной и той же категории';
	end if;
	return new;
end;
$$ language plpgsql;
```
И использует внутри себя функцию, проверяющую по `id_driver` и `category` из вставляемой строки наличие в базе действующего ВУ по `id_driver` с такой же `category`:
```SQL
-- Функция, непосредственно, проверяет, есть ли
-- в базе ВУ действуюшее такой же категории как в аргументе
create or replace function check_equal_category_func(_id_driver int, _category varchar(20))
returns boolean as $$
begin
	if exists (
		select 1 from driver_license
		where id_driver = _id_driver
		and category = _category
		and check_valid_license_func(id_driver_license)
	) then
		return true;
	end if;
	return false;
end;
$$ language plpgsql;
```
В свою очередь, эта функция использует внутри себя функцию, проверяющую, валидно ли ВУ по `id_driver_license`:
```SQL
-- Функция проверяет, не истек ли срок ВУ
create or replace function check_valid_license_func(_id_driver_license int)
returns boolean as $$
declare
	_expiration_date date := (
		select expiration_date from driver_license where id_driver_license = _id_driver_license
	);
begin
	if _id_driver_license = null then
		return false;
	end if;
	if _expiration_date < current_date then
		return false;
	end if;
	return true;
end;
$$ language plpgsql;
```

## 4. VIN должен быть уникальным

Ограничение реализовано на уровне кода оператора создания таблицы:
```SQL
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
```

## 5. Номер водителя должен быть уникальынм

Ограничение реализовано на уровне кода оператора создания таблицы:
```SQL
-- Таблица Водитель
create table driver (
    id_driver serial primary key,
    fio varchar(150) not null,
    birthday date not null check (birthday <= current_date),
    address varchar(200) not null,
    phone_number varchar(20) not null unique
);
```

## 6. Дата выдачи удостоверения должна быть меньше даты окончания его действия

Ограничение реализовано на уровне кода оператора создания таблицы при помощи команды `check`:
```SQL
-- Таблица Водительское_удостоверение
create table driver_license (
    id_driver_license serial primary key,
    id_driver int not null references driver(id_driver) on delete restrict,
    issue_date date not null check (issue_date <= current_date),
    expiration_date date not null,
    category varchar(20) not null,
    check (expiration_date > issue_date)
);
```

## 7. Срок действия ВУ не отрицательный

Ограничение реализовано посредством того, что на уровне оператора создания таблицы `driver_license` выполняется проверка командой `check` того, чтобы дата выдачи была меньше даты окончания, из чего следует, что срок действия ВУ больше нуля:
```SQL
-- Таблица Водительское_удостоверение
create table driver_license (
    id_driver_license serial primary key,
    id_driver int not null references driver(id_driver) on delete restrict,
    issue_date date not null check (issue_date <= current_date),
    expiration_date date not null,
    category varchar(20) not null,
    check (expiration_date > issue_date)
);
```

## 8. Госномер должен быть уникальным

Ограничение реализовано на уровне кода оператора создания таблицы:
```SQL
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
```

## 9. Год выпуска авто >1886 и <current_date

Данное ограничение реализовано на уровне кода оператора создания таблицы командой `check`:
```SQL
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
```

## 10. Нарушение должно быть связано с водителем

Данное ограничение реализовано при помощи триггера. Триггерная функция имеет вид:
```SQL
-- Триггерная функция, проверяющая существование водителя из вставляемой строки о нарушении
create or replace function check_violation_driver_existance_func()
returns trigger as $$
begin
    if not exists (
        select 1
        from driver
        where id_driver = new.id_driver
    ) then
        raise exception 'При регистрации нарушения нужно указывать существующего водителя';
    end if;
    return new;
end;
$$ language plpgsql;
```
Создание триггера имеет вид:
```SQL
-- Триггер, проверяющий, существует ли водитель из вставляемой строки о нарушении
create trigger check_violation_driver_existance_trigger
before insert
on traffic_violation
for each row
execute function check_violation_driver_existance_func();
```
Для 10-го и 12-го ограничений (точнее для их реализации при помощи триггеров по заданию преподавателя) соответствующие механизмы выполнения ограничения из кода оператора создания таблицы были убраны при помощи удаления ограничения по шаблону (Postgre генерирует по шаблону имена ограничений для `create table`):
```SQL
-- Для справки:
-- имя ограничения при создании таблицы PostgreSQL генерирует по шаблону {имя_таблицы}_{имя_столбца}_fkey
alter table traffic_violation
drop constraint traffic_violation_id_driver_fkey;

alter table traffic_violation
drop constraint traffic_violation_id_vehicle_fkey;
```

## 11. Дата нарушения не может быть больше текущей даты

Данное ограничение реализовано на уровне кода оператора создания таблицы при помощи команды `check`:
```SQL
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
```

## 12. Нарушение должно быть связано с ТС

Данное ограничение реализовано при помощи триггера. Триггерная функция имеет вид:
```SQL
-- Аналогичная триггерная функция, проверяющая существование ТС при вставке строки о нарушении
create or replace function check_violation_vehicle_existance_func()
returns trigger as $$
begin
    if not exists (
        select 1
        from vehicle
        where id_vehicle = new.id_vehicle
    ) then
        raise exception 'ТС должно существовать в базе';
    end if;
    return new;
end;
$$ language plpgsql;
```
Создание триггера имеет вид:
```SQL
-- Аналогичный триггер
create trigger check_violation_vehicle_existance_trigger
before insert
on traffic_violation
for each row
execute function check_violation_vehicle_existance_func();
```

## 13. Сумма штрафа должна быть больше нуля

Загвоздка оказалась в том, что поле `штраф` в таблицу с нарушениями не было добавлено (забыли), поэтому было принято решение через `alter` добавить поле и ограничение к таблице:
```SQL
-- Забыли в таблицах поле 'Штраф' :(

-- Поэтому добавляем поле
alter table traffic_violation
add column fine_amount numeric(10,2);

-- Заполняем тестовыми данными 'чтоб было' не null
update traffic_violation
set fine_amount = 1000.00
where fine_amount is null;

-- Вводим к таблице ограничения: не null и больше нуля
alter table traffic_violation
alter column fine_amount set not null;

alter table traffic_violation
add constraint check_fine_amount
check (fine_amount > 0);
```

## 14. Дата ДТП не может быть больше текущей даты

Данное ограничение реализовано на уровне кода оператора создания таблицы при помощи команды `check`:
```SQL
-- Таблица ДТП
create table traffic_accident (
    id_accident serial primary key,
    accident_date date not null check (accident_date <= current_date),
    accident_time time not null,
    accident_location varchar(200) not null,
    accident_description text
);
```

## 15-16. Связь ДТП с хотя бы одним водителем и ТС

Данное ограничение для `traffic_accident` выполняется на уровне кода оператора создания связанной таблицы `accident_involvement` посредством указания `not null` внешних ключей:
```SQL
-- Таблица Участие_в_ДТП (связь многие-ко-многим между ДТП, водителями и ТС)
create table accident_involvement (
    id_involvement serial primary key,
    id_accident int not null references traffic_accident(id_accident) on delete cascade,
    id_driver int not null references driver(id_driver) on delete restrict,
    id_vehicle int not null references vehicle(id_vehicle) on delete restrict,
    damage_degree varchar(100),
    culpability boolean not null
);
```

## 17. Нарушения принимают заранее заданные значения

Данное ограничение реализовано на уровне кода оператора создания таблицы при помощи команды `check`:
```SQL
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
```
