-- Вот последний вроде правильный но не срабатывающий вариант функции
create or replace function check_driver_age_func()
returns trigger as $$
declare
	_birthday date := (
		select birthday from driver where id_driver = new.id_driver
	);
	driver_age int;
begin
	driver_age := extract(year from age(new.issue_date, _birthday));
	if driver_age < 18 then
		raise exception 'Водителю нет 18 лет';
	end if;
	return new;
end;
$$ language plpgsql;