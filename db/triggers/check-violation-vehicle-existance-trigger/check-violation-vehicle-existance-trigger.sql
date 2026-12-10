-- Аналогичный триггер
create trigger check_violation_vehicle_existance_trigger
before insert
on traffic_violation
for each row
execute function check_violation_vehicle_existance_func();