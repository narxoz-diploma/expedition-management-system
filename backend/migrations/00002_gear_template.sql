-- +goose Up
-- Общий шаблон списка снаряжения - итог разбора списка Step Up
-- (supabase/migrations/20260830*). Категория в min_hike_category - с какой
-- сложности вещь становится обязательной.
insert into gear_items (organization_id, slug, name, category, min_hike_category, sort_order) values
  (null, 'boots',      'Обувь с цепким протектором',     'обувь',        1, 10),
  (null, 'backpack',   'Рюкзак от 20 л',                 'снаряжение',   1, 20),
  (null, 'rain',       'Дождевик или мембрана',          'одежда',       1, 30),
  (null, 'water',      'Вода 1,5 л и перекус',           'снаряжение',   1, 40),
  (null, 'sunhat',     'Головной убор и крем от солнца', 'одежда',       1, 48),
  (null, 'warm',       'Тёплый слой',                    'одежда',       2, 50),
  (null, 'poles',      'Трекинговые палки',              'снаряжение',   3, 60),
  (null, 'gloves',     'Шапка и перчатки',               'одежда',       3, 65),
  (null, 'headlamp',   'Налобный фонарь',                'безопасность', 3, 70),
  (null, 'sunglasses', 'Очки от солнца',                 'безопасность', 3, 75),
  (null, 'firstaid',   'Личная аптечка',                 'безопасность', 2, 80),
  (null, 'thermos',    'Термос',                         'снаряжение',   3, 90),
  (null, 'powerbank',  'Повербанк',                      'снаряжение',   3, 95),
  (null, 'spikes',     'Ледоступы',                      'безопасность', 4, 100),
  (null, 'sleeping',   'Спальник',                       'снаряжение',   5, 110);

-- +goose Down
delete from gear_items where organization_id is null;
