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
