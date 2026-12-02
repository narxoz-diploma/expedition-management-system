import { describe, it } from "node:test";
import assert from "node:assert/strict";

import { describeOccupation, OCCUPATION_LABELS_RU } from "./occupation.ts";
import { profileInputSchema } from "./profile-validation.ts";

const describe_ = (over: Partial<Parameters<typeof describeOccupation>[0]>) =>
  describeOccupation({ occupation: null, institution: null, studyYear: null, ...over }, OCCUPATION_LABELS_RU);

function form(over: Record<string, string> = {}) {
  const year = new Date().getUTCFullYear();
  return {
    fullName: "Алия Первая",
    phone: "+7 701 234 56 78",
    birthDate: `${year - 20}-05-05`,
    occupation: "student",
    institution: "Narxoz",
    studyYear: "2",
    fitnessLevel: "2",
    emergencyName: "Мама",
    emergencyPhone: "+7 701 000 00 00",
    consent: "on",
    ...over,
  };
}

describe("строка рода занятий для лидера", () => {
  it("курс у студента, класс у школьника", () => {
    assert.equal(describe_({ occupation: "student", studyYear: 2, institution: "Narxoz" }), "2 курс, Narxoz");
    assert.equal(describe_({ occupation: "schoolchild", studyYear: 9 }), "9 класс");
  });

  it("без года - сам род занятий", () => {
    assert.equal(describe_({ occupation: "working", institution: "Kaspi" }), "Работает, Kaspi");
    assert.equal(describe_({ occupation: "student" }), "Студент");
  });

  it("ничего не указано - ничего и не пишем", () => {
    assert.equal(describe_({}), null);
  });
});

describe("род занятий в форме профиля", () => {
  it("11 класс можно, 11 курс нельзя", () => {
    assert.equal(profileInputSchema.safeParse(form({ occupation: "schoolchild", studyYear: "11" })).success, true);
    const student = profileInputSchema.safeParse(form({ studyYear: "11" }));
    assert.equal(student.success, false);
    assert.equal(student.error?.issues[0].message, "От 1 до 6");
  });

  it("у работающего курс отбрасывается, а место работы остаётся", () => {
    const result = profileInputSchema.safeParse(form({ occupation: "working", institution: "Kaspi" }));
    assert.equal(result.success, true);
    assert.equal(result.data?.studyYear, null);
    assert.equal(result.data?.institution, "Kaspi");
  });

  it("незнакомое значение не принимает", () => {
    assert.equal(profileInputSchema.safeParse(form({ occupation: "pilot" })).success, false);
  });
});
