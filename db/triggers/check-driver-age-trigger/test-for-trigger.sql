-- Вот код проверки: вставка ВУ для малолетнего водителя
insert into driver_license(id_driver, issue_date, expiration_date, category) values
(9, '2026-12-09', '2027-01-01', 'C');

-- Проверка срабатывания триггера на update:
-- пытаемся сдвинуть дату выдачи ВУ водителю так, чтобы ему было < 18
update driver_license
set issue_date = (select birthday + interval '17 years' from driver where id_driver = driver_license.id_driver)
where id_driver_license = 1;
