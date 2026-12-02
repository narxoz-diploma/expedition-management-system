// Сборка листов выгрузки. Чистая функция, без обращений к базе, — чтобы её
// можно было прогнать тестом на настоящих формах данных.
//
// Так и появился баг, ради которого этот модуль выделен: в колонку «Курс»
// (теперь «Учёба или работа») уходило число с типом String, и write-excel-file падал на весь запрос.
// Проверял я тогда генерацию на выдуманных данных, где все ячейки были
// строками, — и не увидел.

import { formatPhone } from "../phone.ts";
import { describeOccupation, OCCUPATION_LABELS_RU, type OccupationLabels } from "../occupation.ts";

import type { RosterEntry } from "./roster.ts";

export type Cell = {
  value: string | number;
  type?: StringConstructor | NumberConstructor;
  fontWeight?: "bold";
};

/**
 * Подписи файла. Русские - по умолчанию: так модуль гоняют тесты, а
 * переведённые приходят из словаря админки (admin.export.sheet).
 */
export type ExportTexts = {
  headers: Record<
    | "number" | "name" | "phone" | "occupation" | "status" | "age" | "fitness" | "attendance"
    | "noShows" | "strikes" | "participant" | "ownPhone" | "contact" | "contactPhone" | "parent",
    string
  >;
  waitlist: string;
  going: string;
  goingManual: string;
  attendance: Record<"arrived" | "completed" | "turned_back" | "no_show", string>;
  noContact: string;
  yes: string;
  fitness: Record<"1" | "2" | "3", string>;
};

export const EXPORT_TEXTS_RU: ExportTexts = {
  headers: {
    number: "№", name: "Имя", phone: "Телефон", occupation: "Учёба или работа", status: "Статус",
    age: "Возраст", fitness: "Форма", attendance: "Отметка", noShows: "Неявки", strikes: "Отметки",
    participant: "Участник", ownPhone: "Его телефон", contact: "Кому звонить", contactPhone: "Телефон",
    parent: "Родитель",
  },
  waitlist: "очередь {n}",
  going: "идёт",
  goingManual: "идёт (вручную)",
  attendance: { arrived: "пришёл", completed: "прошёл", turned_back: "сошёл", no_show: "не пришёл" },
  noContact: "НЕ УКАЗАН",
  yes: "да",
  fitness: { 1: "быстро устаёт", 2: "10 км по холмам", 3: "ходит или бегает регулярно" },
};

const header = (text: string): Cell => ({ value: text, fontWeight: "bold" });
const text = (value: string | number | null | undefined): Cell => ({
  // Приводим явно: значение и объявленный тип обязаны совпадать, иначе
  // библиотека бросает исключение и файл не собирается вовсе.
  value: value === null || value === undefined ? "" : String(value),
  type: String,
});
const number = (value: number): Cell => ({ value, type: Number });

export function statusLabel(entry: RosterEntry, t: ExportTexts = EXPORT_TEXTS_RU): string {
  if (entry.status === "waitlist") {
    return t.waitlist.replace("{n}", String(entry.waitlistPos ?? "")).trim();
  }
  return entry.manualOverride ? t.goingManual : t.going;
}

export function attendanceLabel(entry: RosterEntry, t: ExportTexts = EXPORT_TEXTS_RU): string {
  return entry.attendance ? t.attendance[entry.attendance] : "";
}

/** Лист «Группа»: кто идёт, телефоны, отметки. */
export function buildParticipantsSheet(
  entries: RosterEntry[],
  t: ExportTexts = EXPORT_TEXTS_RU,
  occupationLabels: OccupationLabels = OCCUPATION_LABELS_RU,
): Cell[][] {
  const h = t.headers;
  return [
    [h.number, h.name, h.phone, h.occupation, h.status, h.age, h.fitness, h.attendance, h.noShows, h.strikes].map(header),
    ...entries.map((entry, index) => [
      number(index + 1),
      text(entry.fullName),
      // Телефон строкой: числом Excel съест плюс и ведущие нули.
      text(entry.phone ? formatPhone(entry.phone) : ""),
      text(describeOccupation(entry, occupationLabels) ?? ""),
      text(statusLabel(entry, t)),
      text(entry.ageOnHike),
      // Самооценка, не допуск: в поле лидеру полезнее знать, кого он ведёт,
      // чем гадать по возрасту и курсу.
      text(entry.fitnessLevel ? (t.fitness[String(entry.fitnessLevel) as "1" | "2" | "3"] ?? "") : ""),
      text(attendanceLabel(entry, t)),
      number(entry.noShowCount),
      number(entry.strikes.total),
    ]),
  ];
}

/** Лист «На случай ЧП»: кому звонить по каждому участнику. */
export function buildContactsSheet(entries: RosterEntry[], t: ExportTexts = EXPORT_TEXTS_RU): Cell[][] {
  const h = t.headers;
  return [
    [h.participant, h.ownPhone, h.contact, h.contactPhone, h.parent].map(header),
    ...entries.flatMap((entry) => {
      const phone = entry.phone ? formatPhone(entry.phone) : "";

      if (entry.emergencyContacts.length === 0) {
        // Строка нужна даже без контакта: пустая ячейка в файле — это сигнал
        // лидеру, а пропущенная строка просто останется незамеченной.
        return [
          [text(entry.fullName), text(phone), text(t.noContact), text(""), text("")],
        ];
      }

      return entry.emergencyContacts.map((contact) => [
        text(entry.fullName),
        text(phone),
        text(contact.fullName),
        text(formatPhone(contact.phone)),
        text(contact.isParent ? t.yes : ""),
      ]);
    }),
  ];
}
