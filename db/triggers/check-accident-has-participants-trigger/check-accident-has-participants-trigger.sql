-- Триггерная функция на DELETE accident_involvement:
-- нельзя удалить последнего участника ДТП
create or replace function deny_delete_last_participant()
returns trigger as $$
begin
	if not check_accident_has_participants_func(old.id_accident, old.id_involvement) then
		raise exception 'Нельзя удалить последнего участника ДТП: у ДТП должен остаться хотя бы один участник';
	end if;
	return old;
end;
$$ language plpgsql;

create trigger check_accident_has_participants_delete_trigger
before delete
on accident_involvement
for each row
execute function deny_delete_last_participant();

-- Триггерная функция на UPDATE accident_involvement:
-- если меняется id_accident, у старого ДТП должен остаться хотя бы один участник
create or replace function deny_update_last_participant()
returns trigger as $$
begin
	if new.id_accident <> old.id_accident then
		if not check_accident_has_participants_func(old.id_accident, old.id_involvement) then
			raise exception 'Нельзя перенести последнего участника из ДТП: у старого ДТП должен остаться хотя бы один участник';
		end if;
	end if;
	return new;
end;
$$ language plpgsql;

create trigger check_accident_has_participants_update_trigger
before update
on accident_involvement
for each row
execute function deny_update_last_participant();
