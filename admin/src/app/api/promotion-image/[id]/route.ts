// Gambar Info & Promosi untuk layar admin (V-4, dokumen 48 §10); logika proksi di imageProxy.
import { imageRoutes } from "@/lib/server/imageProxy";

export const { GET, PUT } = imageRoutes((id) => `promotions/${id}/image`);
