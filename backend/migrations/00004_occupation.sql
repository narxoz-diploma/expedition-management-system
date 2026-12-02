-- +goose Up
-- Вместо одного «курса» - кто человек: студент, школьник, работает. Платформа
-- больше не про студенческий клуб, и курс у школьника или у работающего был
-- бы бессмысленным полем. study_year остаётся числом года обучения: курс у
-- студента (1-6), класс у школьника (1-11). Пару «род занятий - допустимый
-- год» держит база, а не только форма.
alter table users
  add column occupation  text check (occupation in ('student', 'schoolchild', 'working', 'other')),
  add column institution text check (char_length(institution) <= 120);

update users set occupation = 'student' where study_year is not null;

alter table users drop constraint users_study_year_check;
alter table users add constraint users_study_year_check check (
  study_year is null
  or (occupation = 'student' and study_year between 1 and 6)
  or (occupation = 'schoolchild' and study_year between 1 and 11)
);

-- +goose Down
alter table users drop constraint users_study_year_check;
update users set study_year = null where study_year > 4 or occupation <> 'student';
alter table users add constraint users_study_year_check check (study_year between 1 and 4);
alter table users drop column institution, drop column occupation;
