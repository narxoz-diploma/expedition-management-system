/**
 * Загрузка снимков: браузер уменьшает файл, а на бэкэнд он уходит через
 * server action. Токен лежит в httpOnly-куке, браузер его не видит, поэтому
 * напрямую в API он идти не может. Уменьшенный снимок весит сотни
 * килобайт, и лишний проход через сервер Next ничего не стоит.
 */

import { uploadAvatarFile, uploadHikePhotoFile } from "@/app/actions/photos";

import { resizeAvatar, resizePhoto } from "./resize";
import { isTooSmallForCover } from "./sizes";

export type UploadedPhoto = { id: string };

export type UploadProgress = {
  index: number;
  total: number;
  fileName: string;
  stage: "resize" | "upload" | "done" | "failed";
};

/**
 * Снимки по одному: упавший файл не роняет остальные, а прогресс честно
 * показывает, на котором мы сейчас.
 */
export async function uploadHikePhotos(
  hikeId: string,
  files: File[],
  onProgress?: (p: UploadProgress) => void,
): Promise<{ uploaded: UploadedPhoto[]; failed: string[]; small: string[] }> {
  const uploaded: UploadedPhoto[] = [];
  const failed: string[] = [];
  const small: string[] = [];

  for (let index = 0; index < files.length; index += 1) {
    const file = files[index];
    const report = (stage: UploadProgress["stage"]) =>
      onProgress?.({ index, total: files.length, fileName: file.name, stage });

    try {
      report("resize");
      const { full, thumb, width } = await resizePhoto(file);
      if (isTooSmallForCover(width)) small.push(file.name);

      report("upload");
      const form = new FormData();
      form.append("full", full, "photo.jpg");
      form.append("thumb", thumb, "thumb.jpg");
      const result = await uploadHikePhotoFile(hikeId, form);
      if (!result.id) throw new Error(result.message ?? "upload failed");

      uploaded.push({ id: result.id });
      report("done");
    } catch (error) {
      console.error(`Не удалось загрузить ${file.name}`, error);
      failed.push(file.name);
      report("failed");
    }
  }

  return { uploaded, failed, small };
}

/** Аватар: уменьшить и загрузить. Возвращает адрес, по которому он виден. */
export async function uploadAvatar(file: File): Promise<string> {
  const blob = await resizeAvatar(file);
  const form = new FormData();
  form.append("file", blob, "avatar.jpg");
  const result = await uploadAvatarFile(form);
  if (!result.url) throw new Error(result.message ?? "upload failed");
  return result.url;
}
