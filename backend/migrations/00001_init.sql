-- +goose Up
-- Схема платформы. Правила перенесены из Step Up (supabase/migrations), но
-- защиту здесь держит сервисный слой Go, а не RLS: в базу ходит только бэкэнд.
--
-- Статусы и роли - text с check, а не enum: новое значение enum нельзя
-- использовать в той же транзакции, где оно добавлено, а check меняется
-- одной миграцией.

create table users (
  id             uuid primary key default gen_random_uuid(),
  email          text not null,
  password_hash  text not null,
  platform_role  text not null default 'user' check (platform_role in ('user', 'admin')),
  full_name      text not null check (length(trim(full_name)) between 2 and 120),
  phone          text check (phone ~ '^\+[1-9]\d{7,14}$'),
  birth_date     date,
  study_year     smallint check (study_year between 1 and 4),
  avatar_key     text,
  bio            text check (length(bio) <= 300),
  instagram      text,
  visited_places text,
  fitness_level  smallint check (fitness_level between 1 and 3),
  consent_pd_at  timestamptz,
  created_at     timestamptz not null default now(),
  updated_at     timestamptz not null default now()
);

-- Email сравнивается без учёта регистра: «Ivan@Mail.kz» и «ivan@mail.kz» -
-- один человек, и второй аккаунт на него заводиться не должен.
create unique index users_email_key on users (lower(email));
create unique index users_phone_key on users (phone) where phone is not null;

create table refresh_tokens (
  id          uuid primary key default gen_random_uuid(),
  user_id     uuid not null references users(id) on delete cascade,
  -- Хеш, а не сам токен: утечка таблицы не должна давать входа.
  token_hash  text not null unique,
  expires_at  timestamptz not null,
  revoked_at  timestamptz,
  created_at  timestamptz not null default now()
);

create index refresh_tokens_user_idx on refresh_tokens (user_id);

create table emergency_contacts (
  id         uuid primary key default gen_random_uuid(),
  user_id    uuid not null references users(id) on delete cascade,
  full_name  text not null,
  phone      text not null check (phone ~ '^\+[1-9]\d{7,14}$'),
  relation   text,
  is_parent  boolean not null default false,
  created_at timestamptz not null default now()
);

create index emergency_contacts_user_idx on emergency_contacts (user_id);

create table organizations (
  id          uuid primary key default gen_random_uuid(),
  slug        text not null unique check (slug ~ '^[a-z0-9][a-z0-9-]{1,48}[a-z0-9]$'),
  name        text not null check (length(trim(name)) between 2 and 120),
  description text,
  city        text,
  timezone    text not null default 'Asia/Almaty',
  created_by  uuid references users(id) on delete set null,
  created_at  timestamptz not null default now(),
  updated_at  timestamptz not null default now()
);

-- Числа правил отметок, по строке на организацию. Отметки не хранятся, а
-- считаются из записей и явки при чтении: накопленный счётчик расходится с
-- правилом, как только правило меняют.
create table organization_settings (
  organization_id       uuid primary key references organizations(id) on delete cascade,
  late_cancel_weight    int not null default 1 check (late_cancel_weight >= 0),
  no_show_weight        int not null default 2 check (no_show_weight >= 0),
  restriction_threshold int not null default 2 check (restriction_threshold >= 1),
  strike_lifetime_hikes int not null default 2 check (strike_lifetime_hikes >= 0),
  strikes_counted_from  timestamptz
);

create table organization_members (
  organization_id     uuid not null references organizations(id) on delete cascade,
  user_id             uuid not null references users(id) on delete cascade,
  role                text not null default 'participant'
                      check (role in ('participant', 'leader', 'admin')),
  status              text not null default 'guest'
                      check (status in ('guest', 'pending', 'member', 'alumni')),
  joined_at           timestamptz,
  verified_by         uuid references users(id) on delete set null,
  verification_method text check (verification_method in
                        ('invite_code', 'phone_match', 'first_hike', 'manual', 'founder')),
  banned_at           timestamptz,
  ban_reason          text,
  club_title          text,
  team_order          int,
  chat_status         text check (chat_status in ('added', 'invited')),
  chat_status_at      timestamptz,
  created_at          timestamptz not null default now(),
  updated_at          timestamptz not null default now(),
  primary key (organization_id, user_id)
);

create index organization_members_user_idx on organization_members (user_id);
create index organization_members_status_idx on organization_members (organization_id, status);

create table invite_codes (
  id              uuid primary key default gen_random_uuid(),
  organization_id uuid not null references organizations(id) on delete cascade,
  code            text not null check (length(code) >= 4),
  label           text,
  expires_at      timestamptz,
  max_uses        int check (max_uses > 0),
  uses            int not null default 0,
  created_by      uuid references users(id) on delete set null,
  created_at      timestamptz not null default now()
);

create unique index invite_codes_org_code_key on invite_codes (organization_id, lower(code));

create table known_member_phones (
  organization_id uuid not null references organizations(id) on delete cascade,
  phone           text not null check (phone ~ '^\+[1-9]\d{7,14}$'),
  note            text,
  added_by        uuid references users(id) on delete set null,
  added_at        timestamptz not null default now(),
  matched_user_id uuid references users(id) on delete set null,
  matched_at      timestamptz,
  primary key (organization_id, phone)
);

create table waiver_forms (
  organization_id uuid not null references organizations(id) on delete cascade,
  kind            text not null check (kind in ('adult', 'minor')),
  file_key        text not null,
  uploaded_by     uuid references users(id) on delete set null,
  updated_at      timestamptz not null default now(),
  primary key (organization_id, kind)
);

-- organization_id null - общий шаблон списка. Новая организация получает
-- его копию и правит под себя.
create table gear_items (
  id                uuid primary key default gen_random_uuid(),
  organization_id   uuid references organizations(id) on delete cascade,
  slug              text not null,
  name              text not null,
  category          text,
  min_hike_category smallint not null default 1 check (min_hike_category between 1 and 5),
  sort_order        int not null default 0
);

create unique index gear_items_template_slug_key on gear_items (slug) where organization_id is null;
create unique index gear_items_org_slug_key on gear_items (organization_id, slug) where organization_id is not null;

create table user_gear (
  user_id    uuid not null references users(id) on delete cascade,
  gear_id    uuid not null references gear_items(id) on delete cascade,
  ownership  text not null default 'none' check (ownership in ('own', 'will_get', 'none')),
  updated_at timestamptz not null default now(),
  primary key (user_id, gear_id)
);

create table events (
  id                     uuid primary key default gen_random_uuid(),
  organization_id        uuid not null references organizations(id) on delete cascade,
  slug                   text not null unique,
  type                   text not null default 'hike'
                         check (type in ('hike', 'tour', 'training', 'trip')),
  title                  text not null check (length(trim(title)) between 3 and 120),
  route_name             text,
  summary                text,
  description            text,
  category               smallint not null check (category between 1 and 5),
  distance_km            numeric(5,1) check (distance_km > 0),
  elevation_gain_m       int check (elevation_gain_m >= 0),
  duration_hours         numeric(4,1) check (duration_hours > 0),
  starts_at              timestamptz not null,
  meeting_point          text,
  meeting_point_url      text,
  registration_opens_at  timestamptz,
  registration_closes_at timestamptz,
  -- Точка маршрута для прогноза: обе координаты или ни одной, высота вместе с
  -- ними. Одна координата - не «заполнено наполовину», а чужая точка.
  route_lat              numeric(8,5) check (route_lat between -90 and 90),
  route_lon              numeric(8,5) check (route_lon between -180 and 180),
  route_altitude_m       int check (route_altitude_m between 0 and 9000),
  capacity               int not null check (capacity > 0),
  open_to_newcomers      boolean not null default false,
  cost_amount            int check (cost_amount >= 0),
  cost_note              text,
  status                 text not null default 'draft'
                         check (status in ('draft', 'published', 'cancelled', 'completed')),
  leader_id              uuid not null references users(id),
  cancelled_reason       text,
  created_at             timestamptz not null default now(),
  updated_at             timestamptz not null default now(),
  constraint events_route_point_complete check ((route_lat is null) = (route_lon is null)),
  constraint events_route_altitude_with_point check (route_lat is null or route_altitude_m is not null),
  constraint events_registration_window check (
    registration_opens_at is null or registration_closes_at is null
    or registration_opens_at < registration_closes_at)
);

create index events_org_status_starts_idx on events (organization_id, status, starts_at);
create index events_status_starts_idx on events (status, starts_at);
create index events_leader_idx on events (leader_id);

create table event_leaders (
  event_id uuid not null references events(id) on delete cascade,
  user_id  uuid not null references users(id) on delete cascade,
  added_by uuid references users(id) on delete set null,
  added_at timestamptz not null default now(),
  primary key (event_id, user_id)
);

create index event_leaders_user_idx on event_leaders (user_id);

create table registrations (
  id                  uuid primary key default gen_random_uuid(),
  event_id            uuid not null references events(id) on delete cascade,
  user_id             uuid not null references users(id) on delete cascade,
  status              text not null check (status in ('confirmed', 'waitlist', 'cancelled')),
  waitlist_pos        int,
  manual_override     boolean not null default false,
  as_leader           boolean not null default false,
  note                text,
  created_at          timestamptz not null default now(),
  promoted_at         timestamptz,
  cancelled_at        timestamptz,
  was_late_cancel     boolean not null default false,
  cancelled_by_leader boolean not null default false,
  chat_status         text check (chat_status in ('added', 'invited')),
  chat_status_at      timestamptz
);

-- Одна активная запись на человека и событие. Вторая параллельная попытка
-- упирается в этот индекс, а не в проверку в коде, которую гонка обходит.
create unique index registrations_unique_active
  on registrations (event_id, user_id) where status <> 'cancelled';
create index registrations_event_idx on registrations (event_id, status, created_at);
create index registrations_user_idx on registrations (user_id);

create table attendance (
  id        uuid primary key default gen_random_uuid(),
  event_id  uuid not null references events(id) on delete cascade,
  user_id   uuid not null references users(id) on delete cascade,
  result    text not null check (result in ('arrived', 'completed', 'turned_back', 'no_show')),
  marked_by uuid references users(id) on delete set null,
  marked_at timestamptz not null default now(),
  unique (event_id, user_id)
);

create index attendance_user_idx on attendance (user_id, result);

create table strike_excuses (
  event_id   uuid not null references events(id) on delete cascade,
  user_id    uuid not null references users(id) on delete cascade,
  kind       text not null check (kind in ('late_cancel', 'no_show')),
  excused_by uuid references users(id) on delete set null,
  excused_at timestamptz not null default now(),
  primary key (event_id, user_id, kind)
);

create table event_photos (
  id          uuid primary key default gen_random_uuid(),
  event_id    uuid not null references events(id) on delete cascade,
  file_key    text not null,
  thumb_key   text not null,
  sort_order  int not null default 0,
  featured    boolean not null default false,
  uploaded_by uuid references users(id) on delete set null,
  created_at  timestamptz not null default now()
);

create index event_photos_event_idx on event_photos (event_id, sort_order);
create index event_photos_featured_idx on event_photos (featured) where featured;

-- +goose Down
drop table if exists event_photos;
drop table if exists strike_excuses;
drop table if exists attendance;
drop table if exists registrations;
drop table if exists event_leaders;
drop table if exists events;
drop table if exists user_gear;
drop table if exists gear_items;
drop table if exists waiver_forms;
drop table if exists known_member_phones;
drop table if exists invite_codes;
drop table if exists organization_members;
drop table if exists organization_settings;
drop table if exists organizations;
drop table if exists emergency_contacts;
drop table if exists refresh_tokens;
drop table if exists users;
