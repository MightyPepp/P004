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