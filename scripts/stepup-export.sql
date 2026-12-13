-- Выгрузка Step Up из Supabase одним JSON для импорта в Expeditions.
-- Телефоны, контакты на случай ЧП, почты и заметки сюда не попадают:
-- демо-база показывается на защите, и личные данные из клуба уходить не должны.
-- Имена участников при импорте заменяются вымышленными.
select jsonb_build_object(
  'exported_at', now(),
  'profiles', (select jsonb_agg(to_jsonb(p) - 'phone' - 'avatar_url' - 'bio' - 'visited_places'
                                - 'ban_reason' - 'instagram') from profiles p),
  'hikes', (select jsonb_agg(to_jsonb(h)) from hikes h),
  'hike_leaders', (select jsonb_agg(to_jsonb(x)) from hike_leaders x),
  'registrations', (select jsonb_agg(to_jsonb(r) - 'note') from registrations r),
  'attendance', (select jsonb_agg(to_jsonb(a)) from attendance a),
  'strike_excuses', (select jsonb_agg(to_jsonb(s)) from strike_excuses s),
  'club_settings', (select jsonb_agg(to_jsonb(c)) from club_settings c),
  'gear_items', (select jsonb_agg(to_jsonb(g)) from gear_items g),
  'user_gear', (select jsonb_agg(to_jsonb(u)) from user_gear u),
  'hike_photos', (select jsonb_agg(to_jsonb(ph)) from hike_photos ph)
) as export;
