create or replace function deny_involvement_duplicate_insert()
returns trigger as $$
begin
    if check_involvement_driver_unique_func(new.id_accident, new.id_driver, 0) then
        raise exception 'Этот водитель уже участвует в данном ДТП';
    end if;
    if check_involvement_vehicle_unique_func(new.id_accident, new.id_vehicle, 0) then
        raise exception 'Это ТС уже участвует в данном ДТП';
    end if;
    return new;
end;
$$ language plpgsql;

create trigger check_involvement_unique_insert_trigger
before insert
on accident_involvement
for each row
execute function deny_involvement_duplicate_insert();

create or replace function deny_involvement_duplicate_update()
returns trigger as $$
begin
    if check_involvement_driver_unique_func(new.id_accident, new.id_driver, old.id_involvement) then
        raise exception 'Этот водитель уже участвует в данном ДТП';
    end if;
    if check_involvement_vehicle_unique_func(new.id_accident, new.id_vehicle, old.id_involvement) then
        raise exception 'Это ТС уже участвует в данном ДТП';
    end if;
    return new;
end;
$$ language plpgsql;

create trigger check_involvement_unique_update_trigger
before update
on accident_involvement
for each row
execute function deny_involvement_duplicate_update();
