-- Триггер, проверяющий, существует ли водитель из вставляемой строки о нарушении
create trigger check_violation_driver_existance_trigger
before insert
on traffic_violation
for each row
execute function check_violation_driver_existance_func();

-- Триггер на изменение
create trigger check_violation_driver_existance_update_trigger
before update
on traffic_violation
for each row
execute function check_violation_driver_existance_func();
