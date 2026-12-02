/**
 * Чем человек занят: вместо одного «курса», который подходил только
 * студенческому клубу. Год обучения есть у учащихся: курс у студента, класс
 * у школьника. Те же правила держит бэкэнд и база (migrations/00004).
 *
 * Модуль без импортов приложения: его берут тесты node --test.
 */

export const OCCUPATIONS = ["student", "schoolchild", "working", "other"] as const;

export type Occupation = (typeof OCCUPATIONS)[number];

export function isOccupation(value: unknown): value is Occupation {
  return OCCUPATIONS.includes(value as Occupation);
}

/** Сколько лет обучения бывает: у кого года нет, того здесь нет. */
export const MAX_STUDY_YEAR: Partial<Record<Occupation, number>> = { student: 6, schoolchild: 11 };

/** Где учится или работает - для «другого» поле не спрашиваем. */
export function hasInstitution(occupation: Occupation | null): boolean {
  return occupation !== null && occupation !== "other";
}

export type OccupationFields = {
  occupation: Occupation | null;
  institution: string | null;
  studyYear: number | null;
};

export type OccupationLabels = Record<Occupation, string> & {
  /** «{n} курс» */
  course: string;
  /** «{n} класс» */
  grade: string;
};

/**
 * Одна строка для лидера: «2 курс, Narxoz University», «9 класс, школа №12»,
 * «Работает, Kaspi». null, если человек ничего не указал.
 */
export function describeOccupation(person: OccupationFields, labels: OccupationLabels): string | null {
  const { occupation, institution, studyYear } = person;
  if (!occupation) return null;

  const year =
    studyYear === null
      ? null
      : occupation === "student"
        ? labels.course.replace("{n}", String(studyYear))
        : occupation === "schoolchild"
          ? labels.grade.replace("{n}", String(studyYear))
          : null;

  const head = year ?? labels[occupation];
  return institution ? `${head}, ${institution}` : head;
}

/** Русские подписи для экранов и выгрузки, где словаря нет под рукой. */
export const OCCUPATION_LABELS_RU: OccupationLabels = {
  student: "Студент",
  schoolchild: "Школьник",
  working: "Работает",
  other: "Другое",
  course: "{n} курс",
  grade: "{n} класс",
};
