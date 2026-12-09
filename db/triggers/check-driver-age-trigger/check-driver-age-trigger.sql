-- Вот код создания триггера
create trigger check_driver_age_for_driving_license_v4
before insert
on driver_license
for each row -- Сколько ж часов я искал ошибку...
execute function check_driver_age_func();