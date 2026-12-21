-- Попытка добавить 2-му водителю второе действующее удостоверение 'B'
insert into driver_license(id_driver, issue_date, expiration_date, category) values
(2, '2026-01-01', '2028-01-01', 'B'); -- Добавили 2-му действующее ВУ с 'B'

-- Проверка update: пытаемся поменять категорию ВУ так,
-- чтобы у водителя появилось два действующих ВУ одной категории
update driver_license
set category = 'B'
where id_driver_license = (
	select id_driver_license from driver_license
	where id_driver = 2 and category <> 'B'
	limit 1
);
