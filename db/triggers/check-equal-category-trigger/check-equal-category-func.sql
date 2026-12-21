-- Функция, непосредственно, проверяет, есть ли
-- в базе ВУ действуюшее такой же категории как в аргументе
create or replace function check_equal_category_func(_id_driver int, _category varchar(20))
returns boolean as $$
begin
	if exists (
		select 1 from driver_license
		where id_driver = _id_driver
		and category = _category
		and check_valid_license_func(id_driver_license)
	) then
		return true;
	end if;
	return false;
end;
$$ language plpgsql;

-- Функция для update: проверяет, есть ли действующее ВУ той же категории
-- у того же водителя, исключая саму изменяемую строку
create or replace function check_equal_category_update_func(
	_id_driver int,
	_category varchar(20),
	_id_driver_license int
)
returns boolean as $$
begin
	if exists (
		select 1 from driver_license
		where id_driver = _id_driver
		and category = _category
		and id_driver_license <> _id_driver_license
		and check_valid_license_func(id_driver_license)
	) then
		return true;
	end if;
	return false;
end;
$$ language plpgsql;
