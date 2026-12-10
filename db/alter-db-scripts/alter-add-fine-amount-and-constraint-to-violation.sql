-- Забыли в таблицах поле 'Штраф' :(

-- Поэтому добавляем поле
alter table traffic_violation
add column fine_amount numeric(10,2);

-- Заполняем тестовыми данными 'чтоб было' не null
update traffic_violation
set fine_amount = 1000.00
where fine_amount is null;

-- Вводим к таблице ограничения: не null и больше нуля
alter table traffic_violation
alter column fine_amount set not null;

alter table traffic_violation
add constraint check_fine_amount
check (fine_amount > 0);