-- Триггерная функция, работающая на основе
-- функции, которая проверяет, есть ли в базе действующее
-- ВУ такой же категории
create or replace function deny_equal_category()
returns trigger as $$
begin
	if check_equal_category_func(new.id_driver, new.category) then
		raise exception 'У водителя не может быть два действующих удостоверения одной и той же категории';
	end if;
	return new;
end;
$$ language plpgsql;

-- Триггерная функция для update: запрещает появление второго действующего
-- ВУ той же категории у того же водителя
create or replace function deny_equal_category_update()
returns trigger as $$
begin
	if check_equal_category_update_func(new.id_driver, new.category, new.id_driver_license) then
		raise exception 'У водителя не может быть два действующих удостоверения одной и той же категории';
	end if;
	return new;
end;
$$ language plpgsql;
