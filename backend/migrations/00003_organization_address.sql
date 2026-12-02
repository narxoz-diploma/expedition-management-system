-- +goose Up
-- Адрес, где организацию найти: улица и дом свободным текстом, как его пишут
-- люди («Талалихина 8/2», «Курмангазы 155а»). Адрес страницы (slug) - другое
-- поле, его собирает сам сервер из названия.
alter table organizations
  add column address text check (char_length(address) <= 200);

-- +goose Down
alter table organizations drop column address;
