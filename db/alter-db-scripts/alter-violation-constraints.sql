-- Для справки:
-- имя ограничения при создании таблицы PostgreSQL генерирует по шаблону {имя_таблицы}_{имя_столбца}_fkey
alter table traffic_violation
drop constraint traffic_violation_id_driver_fkey;

alter table traffic_violation
drop constraint traffic_violation_id_vehicle_fkey;
