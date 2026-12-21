create or replace function check_accident_has_participants_func(
	_id_accident int,
	_exclude_id_involvement int
)
returns boolean as $$
begin
	if exists (
		select 1 from accident_involvement
		where id_accident = _id_accident
		and id_involvement <> _exclude_id_involvement
	) then
		return true;
	end if;
	return false;
end;
$$ language plpgsql;
