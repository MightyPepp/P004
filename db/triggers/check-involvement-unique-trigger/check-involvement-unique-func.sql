create or replace function check_involvement_driver_unique_func(
    _id_accident int,
    _id_driver int,
    _exclude_id_involvement int
)
returns boolean as $$
begin
    if exists (
        select 1 from accident_involvement
        where id_accident = _id_accident
        and id_driver = _id_driver
        and id_involvement <> _exclude_id_involvement
    ) then
        return true;
    end if;
    return false;
end;
$$ language plpgsql;

create or replace function check_involvement_vehicle_unique_func(
    _id_accident int,
    _id_vehicle int,
    _exclude_id_involvement int
)
returns boolean as $$
begin
    if exists (
        select 1 from accident_involvement
        where id_accident = _id_accident
        and id_vehicle = _id_vehicle
        and id_involvement <> _exclude_id_involvement
    ) then
        return true;
    end if;
    return false;
end;
$$ language plpgsql;
