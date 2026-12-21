-- Проверка работы триггера посредством вставки пользователя с несуществующим id
insert into traffic_violation(id_driver, id_vehicle, violation_date, violation_time, violation_location, violation_type) values
(1, 100500, '2026-05-30', '12:00:00', 'г. Екатеринбург, ул. Мира', 'Неправильная парковка');

-- check-violation-driver-existance-trigger/test-for-trigger.sql
-- Пытаемся поменять id_driver у нарушения на несуществующий
update traffic_violation
set id_driver = 100500
where id_violation = 1;
