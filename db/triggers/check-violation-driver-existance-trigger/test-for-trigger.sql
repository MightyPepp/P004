-- Проверка работы триггера посредством вставки пользователя с несуществующим id
insert into traffic_violation(id_driver, id_vehicle, violation_date, violation_time, violation_location, violation_type) values
(100500, 2, '2026-05-30', '12:00:00', 'г. Екатеринбург, ул. Мира', 'Неправильная парковка');

-- check-violation-vehicle-existance-trigger/check-for-trigger.sql
-- Пытаемся поменять id_vehicle у нарушения на несуществующий
update traffic_violation
set id_vehicle = 100500
where id_violation = 1;
