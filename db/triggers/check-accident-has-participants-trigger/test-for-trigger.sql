-- 1) Удаление последнего участника ДТП должно упасть
delete from accident_involvement
where id_involvement = (
	select id_involvement from accident_involvement
	group by id_involvement
	having count(*) = 1
	limit 1
);

-- 2) Перенос последнего участника из ДТП в другое должен упасть
update accident_involvement
set id_accident = (
	select id_accident from traffic_accident
	where id_accident <> accident_involvement.id_accident
	limit 1
)
where id_involvement = (
	select id_involvement from accident_involvement
	group by id_involvement
	having count(*) = 1
	limit 1
);
