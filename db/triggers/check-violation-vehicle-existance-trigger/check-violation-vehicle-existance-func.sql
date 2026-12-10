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