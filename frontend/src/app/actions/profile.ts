"use server";

import { redirect } from "next/navigation";

import { ApiError, api } from "@/lib/api/server";
import { collectFieldErrors, type FieldErrors } from "@/lib/hikes/validation";
import { getDictionary } from "@/lib/i18n/dictionary";
import { getLocale, revalidateLocalized } from "@/lib/i18n/server";
import { getCurrentProfile } from "@/lib/profile";
import { profileInputSchemaFor } from "@/lib/profile-validation";

export type ProfileFormState = {
  errors?: FieldErrors;
  message?: string;
};

/**
 * Сохранение мини-профиля.
 *
 * Куда вернуть человека после сохранения, решает вызывающая страница: чаще
 * всего он попал сюда с карточки похода, на полпути к записи, и возвращать
 * его в профиль вместо похода значит потерять его на ровном месте.
 *
 * Проверка двойная: здесь - чтобы ответить словами нужного языка, на
 * бэкэнде - потому что только она и защищает данные.
 */
export async function saveProfile(
  next: string,
  _prevState: ProfileFormState,
  formData: FormData,
): Promise<ProfileFormState> {
  const [profile, locale] = await Promise.all([getCurrentProfile(), getLocale()]);
  const t = getDictionary(locale).profileActions;
  if (!profile) return { message: t.sessionExpired };

  const parsed = profileInputSchemaFor(locale).safeParse(Object.fromEntries(formData));
  if (!parsed.success) {
    return { errors: collectFieldErrors(parsed.error), message: t.checkFields };
  }
  const input = parsed.data;

  try {
    await api("/me/profile", {
      method: "PUT",
      body: {
        fullName: input.fullName,
        phone: input.phone,
        birthDate: input.birthDate,
        occupation: input.occupation,
        institution: input.institution,
        studyYear: input.studyYear,
        visitedPlaces: input.visitedPlaces,
        fitnessLevel: input.fitnessLevel,
        emergencyName: input.emergencyName,
        emergencyPhone: input.emergencyPhone,
        emergencyIsParent: input.emergencyIsParent,
      },
    });
  } catch (error) {
    if (error instanceof ApiError && error.code === "VALIDATION_ERROR") {
      // Формат телефона уже проверен выше, значит бэкэнду не понравилось
      // другое: номер занят другим профилем.
      const errors: FieldErrors = { ...error.fields };
      if (errors.phone) errors.phone = t.phoneTaken;
      return { errors, message: t.checkFields };
    }
    console.error("Не удалось сохранить профиль", error);
    return { message: t.saveFailed };
  }

  revalidateLocalized("/profile");
  revalidateLocalized("/", "layout");
  redirect(next);
}

/** Файл аватара уже загружен (uploadAvatarFile) - осталось обновить страницы. */
export async function saveAvatar(): Promise<{ message?: string }> {
  revalidateLocalized("/profile");
  revalidateLocalized("/");
  return {};
}
