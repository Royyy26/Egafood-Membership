// Gambar reward untuk layar admin A-22/A-23 (dokumen 39); logika proksi di imageProxy.
import { imageRoutes } from "@/lib/server/imageProxy";

export const { GET, PUT } = imageRoutes((id) => `rewards/${id}/image`);
