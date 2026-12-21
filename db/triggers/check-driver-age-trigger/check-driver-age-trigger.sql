-- Вот код создания триггера
-- Проверка на добавление
create trigger check_driver_age_trigger
before insert
on driver_license
for each row -- Сколько ж часов я искал ошибку...
execute function check_driver_age_func();

-- Проверка на обновление
create trigger check_driver_age_update_trigger
before update
on driver_license
for each row
execute function check_driver_age_func();
