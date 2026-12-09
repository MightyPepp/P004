-- Триггер при вставке проверяет, нет ли уже ВУ действующего
-- с такой же категорией
create trigger check_equal_category_trigger
before insert
on driver_license
for each row
execute function deny_equal_category();
